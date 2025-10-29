"""Data processing worker with progress reporting."""

import time
import logging
from orchestrator_worker import WorkerSDK, WorkerConfig, WorkerCapabilities, TaskPayload

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)

logger = logging.getLogger(__name__)


def process_data(data, sdk, task_id):
    """
    Process data with progress reporting.
    
    Args:
        data: Data to process
        sdk: Worker SDK instance
        task_id: Task ID for progress reporting
    
    Returns:
        Processed data
    """
    items = data.get("items", [])
    total = len(items)
    results = []
    
    logger.info(f"Processing {total} items")
    
    for i, item in enumerate(items):
        # Simulate processing
        time.sleep(0.5)
        
        # Process item
        processed = {
            "original": item,
            "processed": item.upper() if isinstance(item, str) else item,
            "index": i
        }
        results.append(processed)
        
        # Report progress
        progress = (i + 1) / total * 100
        sdk.report_progress(
            task_id,
            progress,
            f"Processed {i + 1}/{total} items"
        )
        logger.info(f"Progress: {progress:.1f}%")
    
    return results


def main():
    """Run data processing worker."""
    # Configure worker
    config = WorkerConfig(
        orchestrator_url="http://localhost:8080",
        account_id="data-processing-account",
        capabilities=WorkerCapabilities(
            tags=["python", "data-processing", "batch"],
            description="Python worker for batch data processing with progress tracking",
            custom_attributes={
                "max_batch_size": 1000,
                "supported_formats": ["json", "csv"]
            }
        )
    )
    
    # Create SDK instance
    sdk = WorkerSDK(config)
    
    # Define task handler
    def handle_task(task: TaskPayload):
        """Handle data processing task."""
        logger.info(f"Starting task: {task.task_id}")
        
        try:
            # Report initial progress
            sdk.report_progress(task.task_id, 0, "Starting data processing")
            
            # Process data
            results = process_data(task.parameters, sdk, task.task_id)
            
            # Report completion
            sdk.report_progress(task.task_id, 100, "Processing complete")
            
            # Return results
            return {
                "status": "success",
                "total_processed": len(results),
                "results": results
            }
            
        except Exception as e:
            logger.error(f"Task failed: {e}")
            sdk.report_failure(task.task_id, str(e), "PROCESSING_ERROR")
            raise
    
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
        logger.info("Worker is ready to process data. Press Ctrl+C to stop.")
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
