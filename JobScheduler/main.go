package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

///////////////////////////////////////////////////////////////
//////////////////////// JOB MODEL ////////////////////////////
///////////////////////////////////////////////////////////////

type JobStatus string

const (
	Pending JobStatus = "PENDING"
	Running JobStatus = "RUNNING"
	Success JobStatus = "SUCCESS"
	Failed  JobStatus = "FAILED"
	Dead    JobStatus = "DEAD"
)

type Job struct {
	ID         string
	ExecuteAt  time.Time
	Interval   time.Duration
	MaxRetries int
	Retries    int
	Status     JobStatus
	Task       func(ctx context.Context) error
}

///////////////////////////////////////////////////////////////
//////////////////////// JOB STORE ////////////////////////////
///////////////////////////////////////////////////////////////

type JobStore interface {
	Save(job *Job)
	FetchAndClaimDueJobs(limit int) []*Job
	Update(job *Job)
}

type InMemoryJobStore struct {
	mu   sync.Mutex
	jobs map[string]*Job
}

func NewInMemoryJobStore() *InMemoryJobStore {
	return &InMemoryJobStore{
		jobs: make(map[string]*Job),
	}
}

func (s *InMemoryJobStore) Save(job *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
}

// Atomic fetch + claim (important for distributed systems)
func (s *InMemoryJobStore) FetchAndClaimDueJobs(limit int) []*Job {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	var result []*Job

	for _, job := range s.jobs {
		if len(result) >= limit {
			break
		}

		if job.Status == Pending && job.ExecuteAt.Before(now) {
			job.Status = Running // CLAIM
			result = append(result, job)
		}
	}

	return result
}

func (s *InMemoryJobStore) Update(job *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
}

///////////////////////////////////////////////////////////////
//////////////////////// BACKOFF //////////////////////////////
///////////////////////////////////////////////////////////////

type BackoffStrategy interface {
	NextDelay(retry int) time.Duration
}

type ExponentialBackoff struct {
	BaseDelay time.Duration
	MaxDelay  time.Duration
}

func (e *ExponentialBackoff) NextDelay(retry int) time.Duration {
	delay := e.BaseDelay * time.Duration(1<<retry)
	if delay > e.MaxDelay {
		return e.MaxDelay
	}
	return delay
}

///////////////////////////////////////////////////////////////
//////////////////////// WORKER POOL //////////////////////////
///////////////////////////////////////////////////////////////

type WorkerPool struct {
	store       JobStore
	backoff     BackoffStrategy
	jobQueue    chan *Job
	workerCount int
	wg          sync.WaitGroup
}

func NewWorkerPool(count int, store JobStore, backoff BackoffStrategy) *WorkerPool {
	return &WorkerPool{
		store:       store,
		backoff:     backoff,
		jobQueue:    make(chan *Job, 100),
		workerCount: count,
	}
}

func (w *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < w.workerCount; i++ {
		w.wg.Add(1)
		go w.worker(ctx)
	}
}

func (w *WorkerPool) worker(ctx context.Context) {
	defer w.wg.Done()

	for {
		select {
		case job := <-w.jobQueue:
			w.execute(ctx, job)
		case <-ctx.Done():
			return
		}
	}
}

func (w *WorkerPool) execute(ctx context.Context, job *Job) {
	jobCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err := job.Task(jobCtx)

	if err != nil {
		job.Retries++

		if job.Retries > job.MaxRetries {
			job.Status = Dead
			w.store.Update(job)
			log.Println("Moved to DLQ:", job.ID)
			return
		}

		delay := w.backoff.NextDelay(job.Retries)
		job.ExecuteAt = time.Now().Add(delay)
		job.Status = Pending
		w.store.Update(job)

		log.Println("Retry scheduled:", job.ID, "after", delay)
		return
	}

	job.Status = Success
	w.store.Update(job)
	log.Println("Job success:", job.ID)

	if job.Interval > 0 {
		job.ExecuteAt = time.Now().Add(job.Interval)
		job.Status = Pending
		job.Retries = 0
		w.store.Update(job)
	}
}

func (w *WorkerPool) Submit(job *Job) {
	w.jobQueue <- job
}

func (w *WorkerPool) Shutdown() {
	close(w.jobQueue)
	w.wg.Wait()
}

///////////////////////////////////////////////////////////////
//////////////////////// SCHEDULER ////////////////////////////
///////////////////////////////////////////////////////////////

type Scheduler struct {
	store   JobStore
	pool    *WorkerPool
	ticker  *time.Ticker
	batchSz int
}

func NewScheduler(store JobStore, pool *WorkerPool, tick time.Duration) *Scheduler {
	return &Scheduler{
		store:   store,
		pool:    pool,
		ticker:  time.NewTicker(tick),
		batchSz: 10,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		for {
			select {
			case <-s.ticker.C:
				jobs := s.store.FetchAndClaimDueJobs(s.batchSz)
				for _, job := range jobs {
					s.pool.Submit(job)
				}
			case <-ctx.Done():
				s.ticker.Stop()
				return
			}
		}
	}()
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {

	ctx, cancel := context.WithCancel(context.Background())

	store := NewInMemoryJobStore()
	backoff := &ExponentialBackoff{
		BaseDelay: time.Second,
		MaxDelay:  30 * time.Second,
	}

	pool := NewWorkerPool(3, store, backoff)
	scheduler := NewScheduler(store, pool, time.Second)

	pool.Start(ctx)
	scheduler.Start(ctx)

	// Sample job
	store.Save(&Job{
		ID:         "job1",
		ExecuteAt:  time.Now().Add(3 * time.Second),
		MaxRetries: 3,
		Status:     Pending,
		Task: func(ctx context.Context) error {
			fmt.Println("Executing job1")
			return fmt.Errorf("fail")
		},
	})

	// Graceful shutdown handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutdown signal received")

	cancel()
	pool.Shutdown()

	log.Println("Scheduler stopped gracefully")
}
