# Quick Start Guide

This guide will help you create your first worker in just a few minutes.

## Prerequisites

- Python 3.8 or higher
- pip package manager
- Access to an Orchestrator instance

## Step 1: Install the SDK

```bash
pip install orchestrator-worker-sdk
```

Or install from source:

```bash
cd sdk/python
pip install -e .
```

## Step 2: Create Your First Worker

Create a new Python file `my_worker.py`:

```python
import time
from orchestrator_worker import WorkerSDK, WorkerConfig, WorkerCapabilities, TaskPayload

# Configure your worker
config = WorkerConfig(
    orchestrator_url="http://localhost:8080",  # Replace with your orchestrator URL
    account_id="my-account-id",                # Replace with your account ID
    capabilities=WorkerCapabilities(
        tags=["python", "demo"],
        description="My first worker"
    )
)

# Create SDK instance
sdk = WorkerSDK(config)

# Define what your worker does
def handle_task(task: TaskPayload):
    print(f"Processing task: {task.task_id}")
    
    # Do your work here
    result = {
        "message": "Hello from my worker!",
        "input": task.parameters
    }
    
    return result

# Register the handler
sdk.on_task(handle_task)

# Start the worker
sdk.register()
sdk.connect()

# Keep running
try:
    print("Worker is running. Press Ctrl+C to stop.")
    while True:
        time.sleep(1)
except KeyboardInterrupt:
    sdk.disconnect()
    print("Worker stopped")
```

## Step 3: Run Your Worker

```bash
python my_worker.py
```

You should see output like:

```
Worker registered with ID: worker-abc123
Connected to orchestrator
Worker is running. Press Ctrl+C to stop.
```

## Step 4: Test Your Worker

Submit a task to the orchestrator that matches your worker's capabilities (tags: `["python", "demo"]`).

Your worker will receive the task, process it, and return the result automatically.

## Next Steps

### Add Progress Reporting

```python
def handle_task(task: TaskPayload):
    sdk.report_progress(task.task_id, 0, "Starting")
    
    # Do work
    time.sleep(2)
    sdk.report_progress(task.task_id, 50, "Half done")
    
    # More work
    time.sleep(2)
    sdk.report_progress(task.task_id, 100, "Complete")
    
    return {"status": "done"}
```

### Handle Errors

```python
def handle_task(task: TaskPayload):
    try:
        # Your work here
        result = process_data(task.parameters)
        return result
    except Exception as e:
        # Error will be automatically reported
        raise
```

### Customize Capabilities

```python
capabilities = WorkerCapabilities(
    tags=["python", "ml", "image-processing"],
    description="ML worker for image classification",
    custom_attributes={
        "gpu_enabled": True,
        "max_image_size": 4096
    }
)
```

### Configure Reconnection

```python
from orchestrator_worker import ReconnectStrategy

config = WorkerConfig(
    orchestrator_url="http://localhost:8080",
    account_id="my-account-id",
    capabilities=capabilities,
    reconnect_strategy=ReconnectStrategy(
        max_retries=10,
        initial_delay=2.0,
        max_delay=120.0
    )
)
```

## Common Issues

### Connection Failed

- Check that the orchestrator URL is correct
- Ensure the orchestrator is running and accessible
- Verify your network connection

### Registration Failed

- Verify your account ID is valid
- Check orchestrator logs for error details
- Ensure the orchestrator API is accessible

### Tasks Not Received

- Verify your worker's capability tags match the task requirements
- Check that your worker is connected (look for "Connected to orchestrator" message)
- Ensure tasks are being submitted to the orchestrator

## Examples

Check out the `examples/` directory for more complete examples:

- **simple_worker.py**: Basic worker implementation
- **data_processing_worker.py**: Worker with progress reporting
- **ml_inference_worker.py**: ML inference worker with error handling

## Getting Help

- Read the full [README.md](README.md) for detailed API documentation
- Check the examples in the `examples/` directory
- Review the orchestrator documentation

## What's Next?

Now that you have a working worker, you can:

1. Customize the task handler for your specific use case
2. Add more sophisticated error handling
3. Implement progress reporting for long-running tasks
4. Deploy your worker to production
5. Scale by running multiple worker instances

Happy coding! 🚀
