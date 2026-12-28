package e2etest

import (
	"os/exec"
	"strconv"
	"strings"

	"github.com/Hidayathamir/storee/pkg/constant/consumergroup"
	"github.com/Hidayathamir/storee/pkg/constant/topic"
)

func consumerBacklog() string {
	output, err := consumerReport()
	if err != nil {
		return "cannot read disposable Kafka offsets: " + err.Error()
	}
	return stalledGroup(output)
}

func consumerReport() (string, error) {
	cmd := exec.Command("timeout", "15", "docker", "compose", "-p", cfg.GetDatabaseName(),
		"-f", "../../docker-compose.yml", "-f", "../../docker-compose.e2e.yml",
		"exec", "-T", "kafka", "kafka-consumer-groups", "--bootstrap-server", "localhost:29092", "--describe", "--all-groups")
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func stalledGroup(report string) string {
	expected := map[string]string{
		consumergroup.UserFollowedNotifyUser:       topic.UserFollowed.Primary,
		consumergroup.UserFollowedBatchStats:       topic.UserFollowed.Primary,
		consumergroup.ImageUploadedNotifyFollowers: topic.ImageUploaded.Primary,
		consumergroup.ImageUploadedSyncSearch:      topic.ImageUploaded.Primary,
		consumergroup.ImageLikedNotifyOwner:        topic.ImageLiked.Primary,
		consumergroup.ImageLikedBatchCount:         topic.ImageLiked.Primary,
		consumergroup.ImageCommentedNotifyOwner:    topic.ImageCommented.Primary,
		consumergroup.ImageCommentedBatchCount:     topic.ImageCommented.Primary,
		consumergroup.ImageDeletedCleanupStorage:   topic.ImageDeleted.Primary,
		consumergroup.MentionSyncNotify:            topic.Mention.Primary,
		consumergroup.NotifLog:                     topic.Notif.Primary,
		consumergroup.EmailVerificationSend:        topic.EmailVerification.Primary,
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(report, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		group := fields[0]
		base := strings.TrimSuffix(group, ".retry")
		name, ok := expected[base]
		if !ok {
			continue
		}
		if base != group {
			name += ".retry"
		}
		end, err := strconv.ParseInt(fields[4], 10, 64)
		if fields[1] != name || err != nil || end < 0 {
			return group
		}
		if fields[3] != fields[4] && !(fields[3] == "-" && end == 0) {
			return group
		}
		seen[group] = true
	}
	for group := range expected {
		if !seen[group] {
			return group
		}
		if !seen[group+".retry"] {
			return group + ".retry"
		}
	}
	return ""
}
