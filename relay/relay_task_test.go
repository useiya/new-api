package relay

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestTaskSubmitResponseCaptureDefersSuccessUntilExplicitWrite(t *testing.T) {
	gin.SetMode(gin.TestMode)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", nil)

	originalWriter := c.Writer
	capture := newTaskSubmitResponseCapture(originalWriter)
	c.Writer = capture
	c.Header("X-Test-Task-Header", "captured")
	c.JSON(http.StatusAccepted, gin.H{"task_id": "task_123"})

	require.Empty(t, recorder.Body.String(), "adaptor success response must be buffered before local task persistence")
	require.Equal(t, http.StatusAccepted, capture.Status())
	require.True(t, capture.Written())

	c.Writer = originalWriter
	result := &TaskSubmitResult{Response: capture.captured()}
	require.NoError(t, result.WriteResponse(c))

	require.Equal(t, http.StatusAccepted, recorder.Code)
	require.Equal(t, "captured", recorder.Header().Get("X-Test-Task-Header"))
	require.Contains(t, recorder.Body.String(), `"task_id":"task_123"`)
}

func TestShouldPersistRealtimeFetchUpdateSkipsTerminalStatusTransitions(t *testing.T) {
	tests := []struct {
		name           string
		previousStatus model.TaskStatus
		currentStatus  model.TaskStatus
		changed        bool
		want           bool
	}{
		{
			name:           "non-terminal progress is safe to persist",
			previousStatus: model.TaskStatusQueued,
			currentStatus:  model.TaskStatusInProgress,
			changed:        true,
			want:           true,
		},
		{
			name:           "success transition is left to billing poller",
			previousStatus: model.TaskStatusInProgress,
			currentStatus:  model.TaskStatusSuccess,
			changed:        true,
			want:           false,
		},
		{
			name:           "failure transition is left to billing poller",
			previousStatus: model.TaskStatusInProgress,
			currentStatus:  model.TaskStatusFailure,
			changed:        true,
			want:           false,
		},
		{
			name:           "metadata change on already-terminal task is safe",
			previousStatus: model.TaskStatusSuccess,
			currentStatus:  model.TaskStatusSuccess,
			changed:        true,
			want:           true,
		},
		{
			name:           "unchanged task is not persisted",
			previousStatus: model.TaskStatusQueued,
			currentStatus:  model.TaskStatusQueued,
			changed:        false,
			want:           false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, shouldPersistRealtimeFetchUpdate(tt.previousStatus, tt.currentStatus, tt.changed))
		})
	}
}
