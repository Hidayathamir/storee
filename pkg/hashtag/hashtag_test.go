package hashtag_test

import (
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/pkg/hashtag"
	"github.com/stretchr/testify/require"
)

func TestExtract(t *testing.T) {
	tests := []struct {
		name    string
		caption string
		want    []string
	}{
		{
			name:    "empty caption",
			caption: "",
			want:    nil,
		},
		{
			name:    "no hashtags",
			caption: "just a plain caption",
			want:    nil,
		},
		{
			name:    "single tag",
			caption: "sunset at the beach #photography",
			want:    []string{"photography"},
		},
		{
			name:    "lowercased and deduplicated",
			caption: "#Travel #travel #TRAVEL",
			want:    []string{"travel"},
		},
		{
			name:    "first seen order",
			caption: "#b #a #c",
			want:    []string{"b", "a", "c"},
		},
		{
			name:    "underscores and digits",
			caption: "#go_1_22 #golang2",
			want:    []string{"go_1_22", "golang2"},
		},
		{
			name:    "leading underscore",
			caption: "#_private",
			want:    []string{"_private"},
		},
		{
			name:    "digits only is invalid",
			caption: "#2024 #123",
			want:    nil,
		},
		{
			name:    "tag starting with a digit is invalid",
			caption: "#123abc #ok",
			want:    []string{"ok"},
		},
		{
			name:    "bare hash is ignored",
			caption: "# # #ok",
			want:    []string{"ok"},
		},
		{
			name:    "punctuation terminates the tag",
			caption: "#go, #rust. #zig!",
			want:    []string{"go", "rust", "zig"},
		},
		{
			name:    "tag at end of caption",
			caption: "no space#attached",
			want:    []string{"attached"},
		},
		{
			name:    "unicode letters",
			caption: "#café #日本語",
			want:    []string{"café", "日本語"},
		},
		{
			name:    "overlong tag is dropped",
			caption: "#" + strings.Repeat("a", 101) + " #ok",
			want:    []string{"ok"},
		},
		{
			name:    "hyphen is not part of a tag",
			caption: "#well-known",
			want:    []string{"well"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, hashtag.Extract(tt.caption))
		})
	}
}
