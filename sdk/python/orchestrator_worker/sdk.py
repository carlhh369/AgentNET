"""Worker SDK main implementation."""

import json
import logging
import time
import threading
from typing import Callable, Dict, Any, Optional, List
from dataclasses import dataclass, asdict
import requests
import websocket


logger = logging.getLogger(__name__)


@dataclass
class WorkerCapabilities:
    """Worker capabilities definition."""
    tags: List[str]
    description: str
    custom_attributes: Optional[Dict[str, Any]] = None

    def to_dict(self) -> Dict[str, Any]:
        """Convert to dictionary."""
        return {
            "tags": self.tags,
            "description": self.description,
            "customAttributes": self.custom_attributes or {}
        }


@dataclass
class ReconnectStrategy:
    """Reconnection strategy configuration."""
    max_retries: int = 5
    initial_delay: float = 1.0
    max_delay: float = 60.0
    backoff_multiplier: float = 2.0


@dataclass
class WorkerConfig:
    """Worker configuration."""
    orchestrator_url: str
    account_id: str
    capabilities: WorkerCapabilities
    reconnect_strategy: Optional[ReconnectStrategy] = None

    def __post_init__(self):
        if self.reconnect_strategy is None:
            self.reconnect_strategy = ReconnectStrategy()


@dataclass
class TaskPayload:
    """Task payload received from orchestrator."""
    task_id: str
    template_id: str
    parameters: Dict[str, Any]

    @classmethod
    def from_dict(cls, data: Dict[str, Any]) -> 'TaskPayload':
        """Create TaskPayload from dictionary."""
        return cls(
            task_id=data.get("taskId", ""),
            template_id=data.get("templateId", ""),
            parameters=data.get("parameters", {})
        )


class WorkerSDK:
    """Worker SDK for connecting to the Orchestrator."""

    def __init__(self, config: WorkerConfig):
        """
        Initialize Worker SDK.
        
        Args:
            config: Worker configuration
        """
        self.config = config
        self.worker_id: Optional[str] = None
        self.token: Optional[str] = None
        self.ws: Optional[websocket.WebSocketApp] = None
        self.task_handler: Optional[Callable[[TaskPayload], Any]] = None
        self.connected = False
        self.should_reconnect = True
        self.reconnect_attempts = 0
        self._ws_thread: Optional[threading.Thread] = None
        self._heartbeat_thread: Optional[threading.Thread] = None
        self._stop_heartbeat = threading.Event()

    def register(self) -> None:
        """
        Register worker with the orchestrator.
        
        Raises:
            Exception: If registration fails
        """
        url = f"{self.config.orchestrator_url}/api/workers/register"
        
        payload = {
            "accountId": self.config.account_id,
            "capabilities": self.config.capabilities.to_dict(),
            "metadata": {}
        }
        
        try:
            response = requests.post(url, json=payload, timeout=10)
            response.raise_for_status()
            
            data = response.json()
            self.worker_id = data.get("workerId")
            self.token = data.get("token")
            
            logger.info(f"Worker registered successfully: {self.worker_id}")
            
        except requests.exceptions.RequestException as e:
            logger.error(f"Failed to register worker: {e}")
            raise Exception(f"Worker registration failed: {e}")

    def connect(self) -> None:
        """
        Connect to the orchestrator via WebSocket.
        
        Raises:
            Exception: If connection fails or worker not registered
        """
        if not self.worker_id or not self.token:
            raise Exception("Worker must be registered before connecting")
        
        ws_url = self.config.orchestrator_url.replace("http://", "ws://").replace("https://", "wss://")
        ws_url = f"{ws_url}/ws/workers?token={self.token}"
        
        self.ws = websocket.WebSocketApp(
            ws_url,
            on_open=self._on_open,
            on_message=self._on_message,
            on_error=self._on_error,
            on_close=self._on_close
        )
        
        self._ws_thread = threading.Thread(target=self._run_websocket, daemon=True)
        self._ws_thread.start()
        
        # Wait for connection
        timeout = 10
        start_time = time.time()
        while not self.connected and time.time() - start_time < timeout:
            time.sleep(0.1)
        
        if not self.connected:
            raise Exception("Failed to establish WebSocket connection")
        
        logger.info("Connected to orchestrator")

    def _run_websocket(self) -> None:
        """Run WebSocket connection."""
        try:
            self.ws.run_forever()
        except Exception as e:
            logger.error(f"WebSocket error: {e}")

    def _on_open(self, ws) -> None:
        """Handle WebSocket connection opened."""
        self.connected = True
        self.reconnect_attempts = 0
        logger.info("WebSocket connection established")
        
        # Start heartbeat
        self._stop_heartbeat.clear()
        self._heartbeat_thread = threading.Thread(target=self._send_heartbeat, daemon=True)
        self._heartbeat_thread.start()

    def _on_message(self, ws, message: str) -> None:
        """
        Handle incoming WebSocket message.
        
        Args:
            ws: WebSocket instance
            message: Message string
        """
        try:
            data = json.loads(message)
            msg_type = data.get("type")
            
            if msg_type == "task":
                self._handle_task(data.get("payload", {}))
            elif msg_type == "ping":
                self._send_pong()
            else:
                logger.warning(f"Unknown message type: {msg_type}")
                
        except json.JSONDecodeError as e:
            logger.error(f"Failed to parse message: {e}")
        except Exception as e:
            logger.error(f"Error handling message: {e}")

    def _on_error(self, ws, error) -> None:
        """Handle WebSocket error."""
        logger.error(f"WebSocket error: {error}")

    def _on_close(self, ws, close_status_code, close_msg) -> None:
        """Handle WebSocket connection closed."""
        self.connected = False
        self._stop_heartbeat.set()
        logger.info(f"WebSocket connection closed: {close_status_code} - {close_msg}")
        
        if self.should_reconnect:
            self._reconnect()

    def _reconnect(self) -> None:
        """Attempt to reconnect with exponential backoff."""
        strategy = self.config.reconnect_strategy
        
        if self.reconnect_attempts >= strategy.max_retries:
            logger.error("Max reconnection attempts reached")
            return
        
        delay = min(
            strategy.initial_delay * (strategy.backoff_multiplier ** self.reconnect_attempts),
            strategy.max_delay
        )
        
        self.reconnect_attempts += 1
        logger.info(f"Reconnecting in {delay}s (attempt {self.reconnect_attempts}/{strategy.max_retries})")
        
        time.sleep(delay)
        
        try:
            self.connect()
        except Exception as e:
            logger.error(f"Reconnection failed: {e}")
            self._reconnect()

    def _send_heartbeat(self) -> None:
        """Send periodic heartbeat messages."""
        while not self._stop_heartbeat.is_set():
            try:
                if self.connected and self.ws:
                    self.ws.send(json.dumps({"type": "heartbeat"}))
                time.sleep(30)  # Send heartbeat every 30 seconds
            except Exception as e:
                logger.error(f"Failed to send heartbeat: {e}")
                break

    def _send_pong(self) -> None:
        """Send pong response to ping."""
        try:
            if self.connected and self.ws:
                self.ws.send(json.dumps({"type": "pong"}))
        except Exception as e:
            logger.error(f"Failed to send pong: {e}")

    def _handle_task(self, payload: Dict[str, Any]) -> None:
        """
        Handle incoming task.
        
        Args:
            payload: Task payload
        """
        if not self.task_handler:
            logger.warning("No task handler registered, ignoring task")
            return
        
        try:
            task = TaskPayload.from_dict(payload)
            logger.info(f"Received task: {task.task_id}")
            
            # Execute task handler in separate thread
            thread = threading.Thread(
                target=self._execute_task,
                args=(task,),
                daemon=True
            )
            thread.start()
            
        except Exception as e:
            logger.error(f"Failed to handle task: {e}")

    def _execute_task(self, task: TaskPayload) -> None:
        """
        Execute task handler.
        
        Args:
            task: Task to execute
        """
        try:
            result = self.task_handler(task)
            self.report_result(task.task_id, result)
        except Exception as e:
            logger.error(f"Task execution failed: {e}")
            self.report_failure(task.task_id, str(e))

    def on_task(self, handler: Callable[[TaskPayload], Any]) -> None:
        """
        Register task handler.
        
        Args:
            handler: Function to handle incoming tasks
        """
        self.task_handler = handler
        logger.info("Task handler registered")

    def report_progress(self, task_id: str, progress: float, message: str = "") -> None:
        """
        Report task progress.
        
        Args:
            task_id: Task ID
            progress: Progress percentage (0-100)
            message: Progress message
        """
        if not self.connected or not self.ws:
            logger.warning("Cannot report progress: not connected")
            return
        
        payload = {
            "type": "progress",
            "payload": {
                "taskId": task_id,
                "progress": progress,
                "message": message
            }
        }
        
        try:
            self.ws.send(json.dumps(payload))
            logger.debug(f"Progress reported for task {task_id}: {progress}%")
        except Exception as e:
            logger.error(f"Failed to report progress: {e}")

    def report_result(self, task_id: str, result: Any) -> None:
        """
        Report task result.
        
        Args:
            task_id: Task ID
            result: Task result
        """
        if not self.connected or not self.ws:
            logger.warning("Cannot report result: not connected")
            return
        
        payload = {
            "type": "result",
            "payload": {
                "taskId": task_id,
                "result": result
            }
        }
        
        try:
            self.ws.send(json.dumps(payload))
            logger.info(f"Result reported for task {task_id}")
        except Exception as e:
            logger.error(f"Failed to report result: {e}")

    def report_failure(self, task_id: str, error: str, error_code: str = "EXECUTION_ERROR") -> None:
        """
        Report task failure.
        
        Args:
            task_id: Task ID
            error: Error message
            error_code: Error code
        """
        if not self.connected or not self.ws:
            logger.warning("Cannot report failure: not connected")
            return
        
        payload = {
            "type": "failure",
            "payload": {
                "taskId": task_id,
                "error": {
                    "code": error_code,
                    "message": error
                }
            }
        }
        
        try:
            self.ws.send(json.dumps(payload))
            logger.info(f"Failure reported for task {task_id}")
        except Exception as e:
            logger.error(f"Failed to report failure: {e}")

    def disconnect(self) -> None:
        """Disconnect from orchestrator."""
        self.should_reconnect = False
        self._stop_heartbeat.set()
        
        if self.ws:
            self.ws.close()
        
        if self._ws_thread and self._ws_thread.is_alive():
            self._ws_thread.join(timeout=5)
        
        if self._heartbeat_thread and self._heartbeat_thread.is_alive():
            self._heartbeat_thread.join(timeout=5)
        
        self.connected = False
        logger.info("Disconnected from orchestrator")
