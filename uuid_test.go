package skin_test

import (
	"testing"

	"github.com/mineatar-io/skin-render/v3"
)

func TestIsSlimFromUUID(t *testing.T) {
	tests := []struct {
		uuid     string
		expected bool
	}{
		{"c06f89064c8a49119c29ea1dbd1aab82", false},
		{"c06f8906-4c8a-4911-9c29-ea1dbd1aab82", false},
		{"6ab4317889fd490597f60f67d9d76fd9", true},
		{"6AB4317889FD490597F60F67D9D76FD9", true},
		{"6ab43178-89fd-4905-97f6-0f67d9d76fd9", true},
		{"", false},
		{"6ab43178", false},
		{"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", false},
	}

	for _, test := range tests {
		if result := skin.IsSlimFromUUID(test.uuid); result != test.expected {
			t.Errorf("IsSlimFromUUID(%q) = %t, expected %t", test.uuid, result, test.expected)
		}
	}
}
