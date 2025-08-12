package workerpool

func (workerPool *WorkerPool) Worker(id int)  {
    defer workerPool.wg.Done()
    for {
        select {
        case <-workerPool.context.Done():
            return
        case job, ok := <-workerPool.jobs:
	    if !ok {
                return
            }
            output := workerPool.handler(job)
            workerPool.results <- output
        }
    }
}

