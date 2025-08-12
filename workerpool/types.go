package workerpool

import (
   "context"
   "sync"
)

type WorkerPool struct {
    numWorkers int
    jobs chan Job
    results chan Result
    context context.Context
    cancel context.CancelFunc
    once sync.Once
    wg sync.WaitGroup
    handler func(Job) Result
}

type Job struct {
    ID int
    Data string
}

type Result struct {
    JobID int
    Data string
    Err error
}

