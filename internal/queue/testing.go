package queue

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// FakeQueue implements a fake queue for testing
type FakeQueue struct {
	jobs          map[string][]Job
	failedJobs    map[string][]Job
	completedJobs map[string][]Job
	mutex         sync.RWMutex
	shouldFail    bool
	failError     error
	delay         time.Duration
	stats         QueueStats
}

// NewFakeQueue creates a new fake queue
func NewFakeQueue() *FakeQueue {
	return &FakeQueue{
		jobs:          make(map[string][]Job),
		failedJobs:    make(map[string][]Job),
		completedJobs: make(map[string][]Job),
		stats:         QueueStats{},
	}
}

// Push pushes a job to the fake queue
func (f *FakeQueue) Push(ctx context.Context, job Job) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.shouldFail {
		return f.failError
	}

	queueName := job.GetQueue()
	if f.jobs[queueName] == nil {
		f.jobs[queueName] = make([]Job, 0)
	}

	f.jobs[queueName] = append(f.jobs[queueName], job)
	f.stats.Pending++
	f.stats.TotalJobs++

	return nil
}

// Pop pops a job from the fake queue
func (f *FakeQueue) Pop(ctx context.Context, queueName string) (Job, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.shouldFail {
		return nil, f.failError
	}

	// Add artificial delay if configured
	if f.delay > 0 {
		time.Sleep(f.delay)
	}

	jobs, exists := f.jobs[queueName]
	if !exists || len(jobs) == 0 {
		return nil, nil
	}

	// Pop the first job
	job := jobs[0]
	f.jobs[queueName] = jobs[1:]
	f.stats.Pending--
	f.stats.Processing++

	return job, nil
}

// Failed marks a job as failed
func (f *FakeQueue) Failed(ctx context.Context, job Job, err error) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	queueName := job.GetQueue()
	if f.failedJobs[queueName] == nil {
		f.failedJobs[queueName] = make([]Job, 0)
	}

	f.failedJobs[queueName] = append(f.failedJobs[queueName], job)
	f.stats.Processing--
	f.stats.Failed++

	return nil
}

// Completed marks a job as completed
func (f *FakeQueue) Completed(ctx context.Context, job Job) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	queueName := job.GetQueue()
	if f.completedJobs[queueName] == nil {
		f.completedJobs[queueName] = make([]Job, 0)
	}

	f.completedJobs[queueName] = append(f.completedJobs[queueName], job)
	f.stats.Processing--
	f.stats.Completed++

	return nil
}

// GetStats returns queue statistics
func (f *FakeQueue) GetStats(ctx context.Context) (QueueStats, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	return f.stats, nil
}

// Size returns the number of jobs in a queue
func (f *FakeQueue) Size(ctx context.Context, queueName string) (int, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	jobs, exists := f.jobs[queueName]
	if !exists {
		return 0, nil
	}

	return len(jobs), nil
}

// Clear clears all jobs from a queue
func (f *FakeQueue) Clear(ctx context.Context, queueName string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	delete(f.jobs, queueName)
	delete(f.failedJobs, queueName)
	delete(f.completedJobs, queueName)

	return nil
}

// Test helper methods for FakeQueue

// ShouldFail makes the queue fail with the given error
func (f *FakeQueue) ShouldFail(err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.shouldFail = true
	f.failError = err
}

// ShouldSucceed makes the queue succeed
func (f *FakeQueue) ShouldSucceed() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.shouldFail = false
	f.failError = nil
}

// SetDelay sets artificial delay for operations
func (f *FakeQueue) SetDelay(delay time.Duration) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.delay = delay
}

// GetJobs returns all jobs in a queue
func (f *FakeQueue) GetJobs(queueName string) []Job {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	jobs, exists := f.jobs[queueName]
	if !exists {
		return nil
	}

	// Return a copy to avoid race conditions
	result := make([]Job, len(jobs))
	copy(result, jobs)
	return result
}

// GetFailedJobs returns all failed jobs in a queue
func (f *FakeQueue) GetFailedJobs(queueName string) []Job {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	jobs, exists := f.failedJobs[queueName]
	if !exists {
		return nil
	}

	// Return a copy to avoid race conditions
	result := make([]Job, len(jobs))
	copy(result, jobs)
	return result
}

// GetCompletedJobs returns all completed jobs in a queue
func (f *FakeQueue) GetCompletedJobs(queueName string) []Job {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	jobs, exists := f.completedJobs[queueName]
	if !exists {
		return nil
	}

	// Return a copy to avoid race conditions
	result := make([]Job, len(jobs))
	copy(result, jobs)
	return result
}

// HasJob checks if a job exists in the queue
func (f *FakeQueue) HasJob(queueName, jobID string) bool {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	jobs, exists := f.jobs[queueName]
	if !exists {
		return false
	}

	for _, job := range jobs {
		if job.GetID() == jobID {
			return true
		}
	}

	return false
}

// JobCount returns the total number of jobs across all queues
func (f *FakeQueue) JobCount() int {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	count := 0
	for _, jobs := range f.jobs {
		count += len(jobs)
	}

	return count
}

// MockJobHandler implements a mock job handler for testing
type MockJobHandler struct {
	mock.Mock
	handledJobs []Job
	failedJobs  []Job
	mutex       sync.RWMutex
}

// NewMockJobHandler creates a new mock job handler
func NewMockJobHandler() *MockJobHandler {
	return &MockJobHandler{
		handledJobs: make([]Job, 0),
		failedJobs:  make([]Job, 0),
	}
}

// Handle handles a job
func (m *MockJobHandler) Handle(ctx context.Context, job Job) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	args := m.Called(ctx, job)
	err := args.Error(0)

	if err == nil {
		m.handledJobs = append(m.handledJobs, job)
	}

	return err
}

// Failed handles job failure
func (m *MockJobHandler) Failed(ctx context.Context, job Job, err error) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	args := m.Called(ctx, job, err)
	m.failedJobs = append(m.failedJobs, job)

	return args.Error(0)
}

// GetHandledJobs returns all handled jobs
func (m *MockJobHandler) GetHandledJobs() []Job {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make([]Job, len(m.handledJobs))
	copy(result, m.handledJobs)
	return result
}

// GetFailedJobs returns all failed jobs
func (m *MockJobHandler) GetFailedJobs() []Job {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make([]Job, len(m.failedJobs))
	copy(result, m.failedJobs)
	return result
}

// Reset resets the mock handler
func (m *MockJobHandler) Reset() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.Mock.ExpectedCalls = nil
	m.Mock.Calls = nil
	m.handledJobs = make([]Job, 0)
	m.failedJobs = make([]Job, 0)
}

// TestJob represents a test job
type TestJob struct {
	*BaseJob
	TestData map[string]interface{}
}

// NewTestJob creates a new test job
func NewTestJob(name, queue string, payload map[string]interface{}) *TestJob {
	return &TestJob{
		BaseJob: &BaseJob{
			ID:         ulid.Make().String(),
			Name:       name,
			Queue:      queue,
			Payload:    payload,
			CreatedAt:  time.Now(),
			MaxRetries: 3,
		},
		TestData: make(map[string]interface{}),
	}
}

// SetTestData sets test-specific data
func (t *TestJob) SetTestData(key string, value interface{}) {
	t.TestData[key] = value
}

// GetTestData gets test-specific data
func (t *TestJob) GetTestData(key string) interface{} {
	return t.TestData[key]
}

// JobAssertions provides assertion helpers for job testing
type JobAssertions struct {
	t *testing.T
}

// NewJobAssertions creates new job assertions
func NewJobAssertions(t *testing.T) *JobAssertions {
	return &JobAssertions{t: t}
}

// AssertJobPushed asserts that a job was pushed to the queue
func (a *JobAssertions) AssertJobPushed(queue *FakeQueue, queueName, jobName string) {
	jobs := queue.GetJobs(queueName)
	found := false
	for _, job := range jobs {
		if job.GetName() == jobName {
			found = true
			break
		}
	}
	assert.True(a.t, found, "Job '%s' was not pushed to queue '%s'", jobName, queueName)
}

// AssertJobNotPushed asserts that a job was not pushed to the queue
func (a *JobAssertions) AssertJobNotPushed(queue *FakeQueue, queueName, jobName string) {
	jobs := queue.GetJobs(queueName)
	found := false
	for _, job := range jobs {
		if job.GetName() == jobName {
			found = true
			break
		}
	}
	assert.False(a.t, found, "Job '%s' was pushed to queue '%s' but should not have been", jobName, queueName)
}

// AssertJobCompleted asserts that a job was completed
func (a *JobAssertions) AssertJobCompleted(queue *FakeQueue, queueName, jobName string) {
	jobs := queue.GetCompletedJobs(queueName)
	found := false
	for _, job := range jobs {
		if job.GetName() == jobName {
			found = true
			break
		}
	}
	assert.True(a.t, found, "Job '%s' was not completed in queue '%s'", jobName, queueName)
}

// AssertJobFailed asserts that a job failed
func (a *JobAssertions) AssertJobFailed(queue *FakeQueue, queueName, jobName string) {
	jobs := queue.GetFailedJobs(queueName)
	found := false
	for _, job := range jobs {
		if job.GetName() == jobName {
			found = true
			break
		}
	}
	assert.True(a.t, found, "Job '%s' did not fail in queue '%s'", jobName, queueName)
}

// AssertQueueSize asserts the queue size
func (a *JobAssertions) AssertQueueSize(queue *FakeQueue, queueName string, expectedSize int) {
	jobs := queue.GetJobs(queueName)
	actualSize := len(jobs)
	assert.Equal(a.t, expectedSize, actualSize, "Queue '%s' size mismatch", queueName)
}

// AssertJobHandled asserts that a job was handled by the handler
func (a *JobAssertions) AssertJobHandled(handler *MockJobHandler, jobName string) {
	jobs := handler.GetHandledJobs()
	found := false
	for _, job := range jobs {
		if job.GetName() == jobName {
			found = true
			break
		}
	}
	assert.True(a.t, found, "Job '%s' was not handled", jobName)
}

// AssertJobPayload asserts job payload contents
func (a *JobAssertions) AssertJobPayload(job Job, expectedPayload map[string]interface{}) {
	payload := job.GetPayload()
	assert.Equal(a.t, expectedPayload, payload, "Job payload mismatch")
}

// AssertJobProperty asserts a specific job property
func (a *JobAssertions) AssertJobProperty(job Job, property string, expectedValue interface{}) {
	var actualValue interface{}

	switch property {
	case "id":
		actualValue = job.GetID()
	case "name":
		actualValue = job.GetName()
	case "queue":
		actualValue = job.GetQueue()
	case "attempts":
		actualValue = job.GetAttempts()
	case "max_attempts":
		actualValue = job.GetMaxRetries()
	case "delay":
		actualValue = job.GetDelay()
	case "created_at":
		actualValue = job.GetCreatedAt()
	default:
		payload := job.GetPayload()
		if payloadMap, ok := payload.(map[string]interface{}); ok {
			actualValue = payloadMap[property]
		}
	}

	assert.Equal(a.t, expectedValue, actualValue, "Job property '%s' mismatch", property)
}

// TestQueueManager manages queues for testing
type TestQueueManager struct {
	queues map[string]*FakeQueue
	mutex  sync.RWMutex
}

// NewTestQueueManager creates a new test queue manager
func NewTestQueueManager() *TestQueueManager {
	return &TestQueueManager{
		queues: make(map[string]*FakeQueue),
	}
}

// GetQueue gets or creates a fake queue
func (m *TestQueueManager) GetQueue(name string) *FakeQueue {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if queue, exists := m.queues[name]; exists {
		return queue
	}

	queue := NewFakeQueue()
	m.queues[name] = queue
	return queue
}

// ClearAll clears all queues
func (m *TestQueueManager) ClearAll() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for _, queue := range m.queues {
		ctx := context.Background()
		for queueName := range queue.jobs {
			queue.Clear(ctx, queueName)
		}
	}
}

// GetAllQueues returns all queues
func (m *TestQueueManager) GetAllQueues() map[string]*FakeQueue {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make(map[string]*FakeQueue)
	for name, queue := range m.queues {
		result[name] = queue
	}
	return result
}

// JobTestHelper provides helper methods for job testing
type JobTestHelper struct {
	queueManager *TestQueueManager
	handlers     map[string]*MockJobHandler
	mutex        sync.RWMutex
}

// NewJobTestHelper creates a new job test helper
func NewJobTestHelper() *JobTestHelper {
	return &JobTestHelper{
		queueManager: NewTestQueueManager(),
		handlers:     make(map[string]*MockJobHandler),
	}
}

// GetQueue gets a fake queue
func (h *JobTestHelper) GetQueue(name string) *FakeQueue {
	return h.queueManager.GetQueue(name)
}

// GetHandler gets or creates a mock handler
func (h *JobTestHelper) GetHandler(name string) *MockJobHandler {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if handler, exists := h.handlers[name]; exists {
		return handler
	}

	handler := NewMockJobHandler()
	h.handlers[name] = handler
	return handler
}

// CreateTestJob creates a test job with default values
func (h *JobTestHelper) CreateTestJob(name, queue string) *TestJob {
	return NewTestJob(name, queue, map[string]interface{}{
		"test":       true,
		"created_by": "test_helper",
	})
}

// CreateTestBatch creates a test batch with multiple jobs
func (h *JobTestHelper) CreateTestBatch(name string, jobCount int) *JobBatch {
	builder := NewBatchBuilder().Name(name)

	for i := 0; i < jobCount; i++ {
		job := h.CreateTestJob(fmt.Sprintf("test_job_%d", i), "test_queue")
		builder.Add(job)
	}

	return builder.Build()
}

// ProcessJob simulates processing a job
func (h *JobTestHelper) ProcessJob(queueName string, handler *MockJobHandler) error {
	queue := h.GetQueue(queueName)
	ctx := context.Background()

	job, err := queue.Pop(ctx, queueName)
	if err != nil {
		return err
	}

	if job == nil {
		return fmt.Errorf("no job available in queue '%s'", queueName)
	}

	if err := handler.Handle(ctx, job); err != nil {
		queue.Failed(ctx, job, err)
		return err
	}

	queue.Completed(ctx, job)
	return nil
}

// ProcessAllJobs processes all jobs in a queue
func (h *JobTestHelper) ProcessAllJobs(queueName string, handler *MockJobHandler) error {
	queue := h.GetQueue(queueName)
	ctx := context.Background()

	for {
		job, err := queue.Pop(ctx, queueName)
		if err != nil {
			return err
		}

		if job == nil {
			break // No more jobs
		}

		if err := handler.Handle(ctx, job); err != nil {
			queue.Failed(ctx, job, err)
			continue
		}

		queue.Completed(ctx, job)
	}

	return nil
}

// Reset resets all queues and handlers
func (h *JobTestHelper) Reset() {
	h.queueManager.ClearAll()

	h.mutex.Lock()
	defer h.mutex.Unlock()

	for _, handler := range h.handlers {
		handler.Reset()
	}
}

// QueueTestSuite provides a test suite for queue functionality
type QueueTestSuite struct {
	helper     *JobTestHelper
	assertions *JobAssertions
	t          *testing.T
}

// NewQueueTestSuite creates a new queue test suite
func NewQueueTestSuite(t *testing.T) *QueueTestSuite {
	return &QueueTestSuite{
		helper:     NewJobTestHelper(),
		assertions: NewJobAssertions(t),
		t:          t,
	}
}

// SetUp sets up the test suite
func (s *QueueTestSuite) SetUp() {
	s.helper.Reset()
}

// TearDown tears down the test suite
func (s *QueueTestSuite) TearDown() {
	s.helper.Reset()
}

// TestJobPushing tests job pushing functionality
func (s *QueueTestSuite) TestJobPushing() {
	queue := s.helper.GetQueue("test_queue")
	job := s.helper.CreateTestJob("test_job", "test_queue")

	ctx := context.Background()
	err := queue.Push(ctx, job)
	assert.NoError(s.t, err)

	s.assertions.AssertJobPushed(queue, "test_queue", "test_job")
	s.assertions.AssertQueueSize(queue, "test_queue", 1)
}

// TestJobProcessing tests job processing functionality
func (s *QueueTestSuite) TestJobProcessing() {
	queue := s.helper.GetQueue("test_queue")
	handler := s.helper.GetHandler("test_handler")
	job := s.helper.CreateTestJob("test_job", "test_queue")

	// Push job
	ctx := context.Background()
	err := queue.Push(ctx, job)
	assert.NoError(s.t, err)

	// Set up handler expectations
	handler.On("Handle", mock.Anything, mock.Anything).Return(nil)

	// Process job
	err = s.helper.ProcessJob("test_queue", handler)
	assert.NoError(s.t, err)

	// Verify
	s.assertions.AssertJobCompleted(queue, "test_queue", "test_job")
	s.assertions.AssertJobHandled(handler, "test_job")
	handler.AssertExpectations(s.t)
}

// TestJobFailure tests job failure handling
func (s *QueueTestSuite) TestJobFailure() {
	queue := s.helper.GetQueue("test_queue")
	handler := s.helper.GetHandler("test_handler")
	job := s.helper.CreateTestJob("test_job", "test_queue")

	// Push job
	ctx := context.Background()
	err := queue.Push(ctx, job)
	assert.NoError(s.t, err)

	// Set up handler to fail
	expectedError := fmt.Errorf("test error")
	handler.On("Handle", mock.Anything, mock.Anything).Return(expectedError)
	handler.On("Failed", mock.Anything, mock.Anything, expectedError).Return(nil)

	// Process job (should fail)
	err = s.helper.ProcessJob("test_queue", handler)
	assert.Error(s.t, err)

	// Verify
	s.assertions.AssertJobFailed(queue, "test_queue", "test_job")
	handler.AssertExpectations(s.t)
}

// TestBatchProcessing tests batch processing functionality
func (s *QueueTestSuite) TestBatchProcessing() {
	queue := s.helper.GetQueue("test_queue")
	handler := s.helper.GetHandler("test_handler")

	// Create and push multiple jobs
	ctx := context.Background()
	jobCount := 5
	for i := 0; i < jobCount; i++ {
		job := s.helper.CreateTestJob(fmt.Sprintf("batch_job_%d", i), "test_queue")
		err := queue.Push(ctx, job)
		assert.NoError(s.t, err)
	}

	// Set up handler expectations
	handler.On("Handle", mock.Anything, mock.Anything).Return(nil)

	// Process all jobs
	err := s.helper.ProcessAllJobs("test_queue", handler)
	assert.NoError(s.t, err)

	// Verify all jobs were processed
	s.assertions.AssertQueueSize(queue, "test_queue", 0)
	assert.Len(s.t, handler.GetHandledJobs(), jobCount)
	handler.AssertExpectations(s.t)
}

// BenchmarkHelper provides helpers for benchmarking queue operations
type BenchmarkHelper struct {
	helper *JobTestHelper
}

// NewBenchmarkHelper creates a new benchmark helper
func NewBenchmarkHelper() *BenchmarkHelper {
	return &BenchmarkHelper{
		helper: NewJobTestHelper(),
	}
}

// BenchmarkJobPushing benchmarks job pushing
func (h *BenchmarkHelper) BenchmarkJobPushing(b *testing.B, jobCount int) {
	queue := h.helper.GetQueue("benchmark_queue")
	ctx := context.Background()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			for i := 0; i < jobCount; i++ {
				job := h.helper.CreateTestJob(fmt.Sprintf("benchmark_job_%d", i), "benchmark_queue")
				queue.Push(ctx, job)
			}
		}
	})
}

// BenchmarkJobProcessing benchmarks job processing
func (h *BenchmarkHelper) BenchmarkJobProcessing(b *testing.B, jobCount int) {
	queue := h.helper.GetQueue("benchmark_queue")
	handler := h.helper.GetHandler("benchmark_handler")
	ctx := context.Background()

	// Pre-populate queue
	for i := 0; i < jobCount; i++ {
		job := h.helper.CreateTestJob(fmt.Sprintf("benchmark_job_%d", i), "benchmark_queue")
		queue.Push(ctx, job)
	}

	handler.On("Handle", mock.Anything, mock.Anything).Return(nil)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			h.helper.ProcessJob("benchmark_queue", handler)
		}
	})
}
