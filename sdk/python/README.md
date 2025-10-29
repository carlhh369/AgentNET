# Orchestrator Worker SDK for Python

Python SDK for building workers that connect to the Decentralized Agent Scheduler.

## Installation

```bash
pip install orchestrator-worker-sdk
```

Or install from source:

```bash
cd sdk/python
pip install -e .
```

## Quick Start

Here's a simple example of creating a worker:

```python
from orchestrator_worker import WorkerSDK, WorkerConfig, WorkerCapabilities, TaskPayload

# Configure worker
config = WorkerConfig(
    orchestrator_url="http://localhost:8080",
    account_id="your-account-id",
    capabilities=WorkerCapabilities(
        tags=["python", "data-processing"],
        description="Python worker for data processing tasks"
    )
)

# Create SDK instance
sdk = WorkerSDK(config)

# Define task handler
def handle_task(task: TaskPayload):
    print(f"Processing task: {task.task_id}")
    
    # Report progress
    sdk.report_progress(task.task_id, 50, "Processing...")
    
    # Do work
    result = {"status": "success", "data": task.parameters}
    
    return result

# Register handler
sdk.on_task(handle_task)

# Register and connect
sdk.register()
sdk.connect()

# Keep running
try:
    while True:
        time.sleep(1)
except KeyboardInterrupt:
    sdk.disconnect()
```

## Features

- **Easy Registration**: Simple API for registering workers with the orchestrator
- **WebSocket Connection**: Persistent connection for receiving tasks in real-time
- **Automatic Reconnection**: Built-in reconnection strategy with exponential backoff
- **Progress Reporting**: Report task progress to the orchestrator
- **Result Reporting**: Send task results back to the orchestrator
- **Error Handling**: Report task failures with error details
- **Heartbeat**: Automatic heartbeat to maintain connection health

## API Reference

### WorkerConfig

Configuration for the worker.

**Parameters:**
- `orchestrator_url` (str): URL of the orchestrator service
- `account_id` (str): Your account ID
- `capabilities` (WorkerCapabilities): Worker capabilities
- `reconnect_strategy` (ReconnectStrategy, optional): Reconnection configuration

### WorkerCapabilities

Defines worker capabilities.

**Parameters:**
- `tags` (List[str]): List of capability tags
- `description` (str): Description of worker capabilities
- `custom_attributes` (Dict[str, Any], optional): Additional custom attributes

### ReconnectStrategy

Reconnection strategy configuration.

**Parameters:**
- `max_retries` (int): Maximum number of reconnection attempts (default: 5)
- `initial_delay` (float): Initial delay in seconds (default: 1.0)
- `max_delay` (float): Maximum delay in seconds (default: 60.0)
- `backoff_multiplier` (float): Backoff multiplier (default: 2.0)

### WorkerSDK

Main SDK class for worker implementation.

#### Methods

##### `register() -> None`

Register the worker with the orchestrator. Must be called before `connect()`.

**Raises:**
- `Exception`: If registration fails

##### `connect() -> None`

Connect to the orchestrator via WebSocket.

**Raises:**
- `Exception`: If connection fails or worker not registered

##### `on_task(handler: Callable[[TaskPayload], Any]) -> None`

Register a task handler function.

**Parameters:**
- `handler`: Function that takes a `TaskPayload` and returns a result

##### `report_progress(task_id: str, progress: float, message: str = "") -> None`

Report task progress to the orchestrator.

**Parameters:**
- `task_id`: Task ID
- `progress`: Progress percentage (0-100)
- `message`: Optional progress message

##### `report_result(task_id: str, result: Any) -> None`

Report task result to the orchestrator.

**Parameters:**
- `task_id`: Task ID
- `result`: Task result (will be JSON serialized)

##### `report_failure(task_id: str, error: str, error_code: str = "EXECUTION_ERROR") -> None`

Report task failure to the orchestrator.

**Parameters:**
- `task_id`: Task ID
- `error`: Error message
- `error_code`: Error code (default: "EXECUTION_ERROR")

##### `disconnect() -> None`

Disconnect from the orchestrator and clean up resources.

### TaskPayload

Task payload received from the orchestrator.

**Attributes:**
- `task_id` (str): Unique task identifier
- `template_id` (str): Task template ID
- `parameters` (Dict[str, Any]): Task parameters

## Advanced Usage

### Custom Reconnection Strategy

```python
from orchestrator_worker import ReconnectStrategy

config = WorkerConfig(
    orchestrator_url="http://localhost:8080",
    account_id="your-account-id",
    capabilities=WorkerCapabilities(
        tags=["python"],
        description="My worker"
    ),
    reconnect_strategy=ReconnectStrategy(
        max_retries=10,
        initial_delay=2.0,
        max_delay=120.0,
        backoff_multiplier=2.5
    )
)
```

### Progress Reporting

```python
def handle_task(task: TaskPayload):
    total_steps = 10
    
    for i in range(total_steps):
        # Do work
        time.sleep(1)
        
        # Report progress
        progress = (i + 1) / total_steps * 100
        sdk.report_progress(task.task_id, progress, f"Step {i+1}/{total_steps}")
    
    return {"status": "completed"}
```

### Error Handling

```python
def handle_task(task: TaskPayload):
    try:
        # Do work
        result = process_data(task.parameters)
        return result
    except ValueError as e:
        # Report specific error
        sdk.report_failure(task.task_id, str(e), "VALIDATION_ERROR")
        raise
    except Exception as e:
        # Report general error
        sdk.report_failure(task.task_id, str(e), "EXECUTION_ERROR")
        raise
```

### Logging

The SDK uses Python's standard logging module. Configure logging in your application:

```python
import logging

logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
```

## Examples

See the `examples/` directory for complete working examples:

- `simple_worker.py`: Basic worker implementation
- `data_processing_worker.py`: Worker with progress reporting
- `ml_inference_worker.py`: Machine learning inference worker

## Requirements

- Python 3.8+
- websocket-client >= 1.6.0
- requests >= 2.31.0

## License

MIT License
