"""Simple worker example."""

import time
import logging
from orchestrator_worker import WorkerSDK, WorkerConfig, WorkerCapabilities, TaskPayload

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)

logger = logging.getLogger(__name__)


def main():
    """Run simple worker."""
    # Configure worker
    config = WorkerConfig(
        orchestrator_url="http://localhost:8080",
        account_id="simple-worker-account",
        capabilities=WorkerCapabilities(
            tags=["python", "simple"],
            description="Simple Python worker for basic tasks"
        )
    )
    
    # Create SDK instance
    sdk = WorkerSDK(config)
    
    # Define task handler
    def handle_task(task: TaskPayload):
        """Handle incoming task."""
        logger.info(f"Received task: {task.task_id}")
        logger.info(f"Template: {task.template_id}")
        logger.info(f"Parameters: {task.parameters}")
        
        # Simulate work
        time.sleep(2)
        
        # Return result
        result = {
            "status": "success",
            "message": "Task completed successfully",
            "input": task.parameters
        }
        
        logger.info(f"Task {task.task_id} completed")
        return result
    
    # Register handler
    sdk.on_task(handle_task)
    
    try:
        # Register and connect
        logger.info("Registering worker...")
        sdk.register()
        logger.info(f"Worker registered with ID: {sdk.worker_id}")
        
        logger.info("Connecting to orchestrator...")
        sdk.connect()
        logger.info("Connected successfully")
        
        # Keep running
        logger.info("Worker is ready to receive tasks. Press Ctrl+C to stop.")
        while True:
            time.sleep(1)
            
    except KeyboardInterrupt:
        logger.info("Shutting down...")
    except Exception as e:
        logger.error(f"Error: {e}")
    finally:
        sdk.disconnect()
        logger.info("Worker stopped")


if __name__ == "__main__":
    main()
