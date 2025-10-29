# Worker SDK Examples

This directory contains example implementations of workers using the Orchestrator Worker SDK.

## Examples

### 1. Simple Worker (`simple_worker.py`)

A basic worker that demonstrates the core functionality:
- Worker registration
- Connection management
- Task handling
- Basic result reporting

**Use case**: Getting started, understanding the basics

**Run**:
```bash
python simple_worker.py
```

### 2. Data Processing Worker (`data_processing_worker.py`)

A worker that processes batch data with progress reporting:
- Progress tracking and reporting
- Batch processing
- Custom capabilities with attributes
- Error handling

**Use case**: Batch data processing, ETL tasks, data transformation

**Run**:
```bash
python data_processing_worker.py
```

**Example task parameters**:
```json
{
  "items": ["item1", "item2", "item3", "item4", "item5"]
}
```

### 3. ML Inference Worker (`ml_inference_worker.py`)

A worker that performs machine learning inference:
- Model initialization
- Multi-stage progress reporting
- Input validation
- Detailed error handling with error codes

**Use case**: ML model serving, inference tasks, prediction services

**Run**:
```bash
python ml_inference_worker.py
```

**Example task parameters**:
```json
{
  "input": {
    "text": "This is a sample input for classification"
  }
}
```

## Prerequisites

Before running any example, ensure you have:

1. Installed the SDK:
   ```bash
   pip install -e ..
   ```

2. An Orchestrator instance running (default: `http://localhost:8080`)

3. Updated the configuration in each example:
   - `orchestrator_url`: Your orchestrator URL
   - `account_id`: Your account ID

## Configuration

Each example can be configured by modifying the `WorkerConfig` section:

```python
config = WorkerConfig(
    orchestrator_url="http://localhost:8080",  # Change this
    account_id="your-account-id",              # Change this
    capabilities=WorkerCapabilities(
        tags=["python", "your-tags"],          # Customize tags
        description="Your description"
    )
)
```

## Testing

To test an example:

1. Start the orchestrator
2. Run the worker example
3. Submit a task with matching capability tags
4. Observe the worker processing the task

## Creating Your Own Worker

Use these examples as templates:

1. Copy an example that's closest to your use case
2. Modify the `handle_task` function with your logic
3. Update the capabilities to match your worker's abilities
4. Add any necessary dependencies to your project

## Common Patterns

### Progress Reporting

```python
def handle_task(task: TaskPayload):
    sdk.report_progress(task.task_id, 0, "Starting")
    # Do work
    sdk.report_progress(task.task_id, 50, "Halfway")
    # More work
    sdk.report_progress(task.task_id, 100, "Done")
    return result
```

### Error Handling

```python
def handle_task(task: TaskPayload):
    try:
        result = do_work(task.parameters)
        return result
    except ValueError as e:
        sdk.report_failure(task.task_id, str(e), "VALIDATION_ERROR")
        raise
    except Exception as e:
        sdk.report_failure(task.task_id, str(e), "EXECUTION_ERROR")
        raise
```

### Long-Running Tasks

```python
def handle_task(task: TaskPayload):
    total_steps = 100
    for i in range(total_steps):
        # Do work
        process_step(i)
        
        # Report progress periodically
        if i % 10 == 0:
            progress = (i / total_steps) * 100
            sdk.report_progress(task.task_id, progress, f"Step {i}/{total_steps}")
    
    return result
```

## Troubleshooting

### Worker Not Receiving Tasks

- Check that capability tags match the task requirements
- Verify the worker is connected (look for "Connected successfully" message)
- Ensure tasks are being submitted to the orchestrator

### Connection Issues

- Verify the orchestrator URL is correct
- Check network connectivity
- Review orchestrator logs for errors

### Task Failures

- Check worker logs for error messages
- Verify task parameters are correct
- Ensure all required dependencies are installed

## Next Steps

- Read the [Quick Start Guide](../QUICKSTART.md)
- Review the [API Documentation](../README.md)
- Deploy your worker to production
- Scale by running multiple worker instances
