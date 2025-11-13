// Package helpers provides common utilities for unit tests
package helpers

import (
	"context"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"project/tests/testutils/mocks"
)

// TestContext represents a common test context with mocks and utilities
type TestContext struct {
	T          *testing.T
	Ctx        context.Context
	MockCtrl   *gomock.Controller
	MockLogger *mocks.MockLogger
	MockMediator *mocks.MockMediator
	MockUoW    *mocks.MockUnitOfWork
	GinContext *gin.Context
}

// NewTestContext creates a new test context with common mocks initialized
func NewTestContext(t *testing.T) *TestContext {
	ctrl := gomock.NewController(t)
	
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)
	
	return &TestContext{
		T:          t,
		Ctx:        context.Background(),
		MockCtrl:   ctrl,
		MockLogger: mocks.NewMockLogger(ctrl),
		MockMediator: mocks.NewMockMediator(ctrl),
		MockUoW:    mocks.NewMockUnitOfWork(ctrl),
	}
}

// Cleanup performs cleanup operations after test
func (tc *TestContext) Cleanup() {
	tc.MockCtrl.Finish()
}

// AssertNoCalls verifies that no unexpected calls were made to mocks
func (tc *TestContext) AssertNoCalls() {
	// MockCtrl.Finish() will be called in cleanup to verify expectations
}

// WithTimeout creates a context with timeout for testing async operations
func (tc *TestContext) WithTimeout(timeout time.Duration) context.Context {
	ctx, _ := context.WithTimeout(tc.Ctx, timeout)
	return ctx
}

// AssertError verifies that an error occurred with expected properties
func AssertError(t *testing.T, err error, expectedMessage string) {
	t.Helper()
	require.Error(t, err)
	assert.Contains(t, err.Error(), expectedMessage)
}

// AssertNoError verifies that no error occurred
func AssertNoError(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err)
}

// AssertNotNil verifies that a value is not nil
func AssertNotNil(t *testing.T, value interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.NotNil(t, value, msgAndArgs...)
}

// AssertEqual verifies that two values are equal
func AssertEqual[T comparable](t *testing.T, expected, actual T, msgAndArgs ...interface{}) {
	t.Helper()
	assert.Equal(t, expected, actual, msgAndArgs...)
}

// AssertTrue verifies that a condition is true
func AssertTrue(t *testing.T, condition bool, msgAndArgs ...interface{}) {
	t.Helper()
	assert.True(t, condition, msgAndArgs...)
}

// AssertFalse verifies that a condition is false
func AssertFalse(t *testing.T, condition bool, msgAndArgs ...interface{}) {
	t.Helper()
	assert.False(t, condition, msgAndArgs...)
}

// MockLoggerExpectations sets up common logger expectations
func (tc *TestContext) MockLoggerExpectInfo(message string, times int) {
	tc.MockLogger.EXPECT().Info(message, gomock.Any()).Times(times)
}

func (tc *TestContext) MockLoggerExpectError(message string, times int) {
	tc.MockLogger.EXPECT().Error(message, gomock.Any()).Times(times)
}

func (tc *TestContext) MockLoggerExpectWarn(message string, times int) {
	tc.MockLogger.EXPECT().Warn(message, gomock.Any()).Times(times)
}

func (tc *TestContext) MockLoggerExpectDebug(message string, times int) {
	tc.MockLogger.EXPECT().Debug(message, gomock.Any()).Times(times)
}

// MockMediatorExpectations sets up common mediator expectations
func (tc *TestContext) MockMediatorExpectSend(expectedRequest interface{}, response interface{}, err error) {
	tc.MockMediator.EXPECT().
		Send(tc.Ctx, expectedRequest).
		Return(response, err).
		Times(1)
}

func (tc *TestContext) MockMediatorExpectSendTimes(expectedRequest interface{}, response interface{}, err error, times int) {
	tc.MockMediator.EXPECT().
		Send(tc.Ctx, expectedRequest).
		Return(response, err).
		Times(times)
}

// Test data creation helpers
func CreateTestProductID() string {
	return "MLU123456789"
}

func CreateInvalidProductID() string {
	return ""
}

func CreateMalformedProductID() string {
	return "INVALID_ID_WITH_SPECIAL_CHARS!@#"
}

func CreateTestCategoryID() int {
	return 1
}

func CreateInvalidCategoryID() string {
	return "not-a-number"
}

func CreateTestBrandID() int {
	return 1
}

func CreateInvalidBrandID() string {
	return "not-a-number"
}