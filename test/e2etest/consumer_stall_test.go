package e2etest

import (
	"os/exec"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// stall is longer than the fixed waits that these helpers replaced.
const stall = 6 * time.Second

func workerConsumer(action string) ([]byte, error) {
	return exec.Command("timeout", "30", "docker", "compose", "-p", cfg.GetDatabaseName(),
		"-f", "../../docker-compose.yml", "-f", "../../docker-compose.e2e.yml", action, "workerconsumer").CombinedOutput()
}

// pauseConsumer freezes the real consumer process and returns its release.
func pauseConsumer(t *testing.T) func() {
	t.Helper()
	output, err := workerConsumer("pause")
	require.NoError(t, err, string(output))
	paused := true
	resume := func() {
		if !paused {
			return
		}
		paused = false
		output, err := workerConsumer("unpause")
		require.NoError(t, err, string(output))
	}
	t.Cleanup(resume)
	return resume
}

func TestCleanupWaitsForStalledConsumer(t *testing.T) {
	ClearAll()
	registerDefaultUser(t)
	user := GetFirstUser(t)
	WaitForAsyncEventsToDrain()

	resume := pauseConsumer(t)
	key := uuid.NewString()
	recipient := "stall-" + key + "@example.com"
	produceWithKey(t, topic.EmailVerification.Primary, dto.EmailVerificationEvent{
		UserID: user.ID, Email: recipient, Name: user.Name, Token: "abcdef0123456789",
	}, key)

	done := make(chan struct{})
	go func() {
		defer close(done)
		ClearAll()
	}()
	select {
	case <-done:
		require.Fail(t, "cleanup finished while the consumer was stalled")
	case <-time.After(stall):
	}
	var users int64
	require.NoError(t, db.Model(&entity.User{}).Where("id = ?", user.ID).Count(&users).Error)
	require.EqualValues(t, 1, users, "nothing may be deleted before processing ends")

	resume()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		require.Fail(t, "cleanup did not finish after the consumer resumed")
	}
	require.Len(t, verificationTokensFor(recipient), 1)
	require.NoError(t, db.Model(&entity.User{}).Where("id = ?", user.ID).Count(&users).Error)
	require.Zero(t, users)
}
