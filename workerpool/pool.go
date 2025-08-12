package workerpool

import (
    "context"
)

func NewWorkerPool(numWorkers int, handler func(Job) Result) *WorkerPool {
    context, cancel := context.WithCancel(context.Background())
    
    workerPool := &WorkerPool{
    numWorkers: numWorkers,
    jobs: make(chan Job, 1000),
    results: make(chan Result, 1000),
    context: context,
    cancel: cancel,
    handler: handler,
    }

    for i := range numWorkers {
        workerPool.wg.Add(1)
        go workerPool.Worker(i+1)
    }

    return workerPool
}

func (workerPool *WorkerPool) Stop() {
    workerPool.once.Do(func() {
        workerPool.cancel()
        close(workerPool.jobs)
        workerPool.wg.Wait()
        close(workerPool.results)
    })
}
