"""Machine learning inference worker example."""

import time
import logging
from orchestrator_worker import WorkerSDK, WorkerConfig, WorkerCapabilities, TaskPayload

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)

logger = logging.getLogger(__name__)


class MLModel:
    """Mock ML model for demonstration."""
    
    def __init__(self):
        """Initialize model."""
        self.loaded = False
    
    def load(self):
        """Load model."""
        logger.info("Loading ML model...")
        time.sleep(1)  # Simulate model loading
        self.loaded = True
        logger.info("Model loaded successfully")
    
    def predict(self, input_data):
        """
        Make prediction.
        
        Args:
            input_data: Input data for prediction
        
        Returns:
            Prediction result
        """
        if not self.loaded:
            raise RuntimeError("Model not loaded")
        
        # Simulate inference
        time.sleep(0.5)
        
        # Mock prediction
        return {
            "prediction": "positive",
            "confidence": 0.95,
            "input": input_data
        }


def main():
    """Run ML inference worker."""
    # Initialize model
    model = MLModel()
    model.load()
    
    # Configure worker
    config = WorkerConfig(
        orchestrator_url="http://localhost:8080",
        account_id="ml-inference-account",
        capabilities=WorkerCapabilities(
            tags=["python", "ml", "inference", "classification"],
            description="Python worker for ML model inference",
            custom_attributes={
                "model_type": "classification",
                "framework": "pytorch",
                "gpu_enabled": False
            }
        )
    )
    
    # Create SDK instance
    sdk = WorkerSDK(config)
    
    # Define task handler
    def handle_task(task: TaskPayload):
        """Handle ML inference task."""
        logger.info(f"Starting inference task: {task.task_id}")
        
        try:
            # Report progress
            sdk.report_progress(task.task_id, 10, "Preparing input data")
            
            # Get input data
            input_data = task.parameters.get("input")
            if not input_data:
                raise ValueError("No input data provided")
            
            # Report progress
            sdk.report_progress(task.task_id, 30, "Running inference")
            
            # Run inference
            prediction = model.predict(input_data)
            
            # Report progress
            sdk.report_progress(task.task_id, 90, "Processing results")
            
            # Prepare result
            result = {
                "status": "success",
                "prediction": prediction,
                "model_info": {
                    "type": "classification",
                    "version": "1.0.0"
                }
            }
            
            # Report completion
            sdk.report_progress(task.task_id, 100, "Inference complete")
            
            logger.info(f"Task {task.task_id} completed successfully")
            return result
            
        except ValueError as e:
            logger.error(f"Validation error: {e}")
            sdk.report_failure(task.task_id, str(e), "VALIDATION_ERROR")
            raise
        except Exception as e:
            logger.error(f"Inference failed: {e}")
            sdk.report_failure(task.task_id, str(e), "INFERENCE_ERROR")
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
        logger.info("Worker is ready for inference tasks. Press Ctrl+C to stop.")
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
