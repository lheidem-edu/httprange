package httprange

import (
	"reflect"
	"testing"
)

func TestIsNumeric(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"12345", true},
		{"00001", true},
		{"", false},
		{"12a34", false},
		{"-1234", false},
		{"12.34", false},
		{" 1234 ", false},
	}

	for _, tt := range tests {
		result := IsNumeric(tt.input)
		if result != tt.expected {
			t.Errorf("IsNumeric(%q) = %v; want %v", tt.input, result, tt.expected)
		}
	}
}

func TestParse(t *testing.T) {
	length := int64(1024)

	tests := []struct {
		input    string
		expected []HTTPRange
		throw    bool
	}{
		{"bytes=0-511", []HTTPRange{{Start: 0, End: 511}}, false},
		{"bytes=512-1023", []HTTPRange{{Start: 512, End: 1023}}, false},

		{"bytes=0-", []HTTPRange{{Start: 0, End: 1023}}, false},

		{"bytes=-512", []HTTPRange{{Start: 512, End: 1023}}, false},
		{"bytes=512-", []HTTPRange{{Start: 512, End: 1023}}, false},

		{"bytes=0-99,200-299", []HTTPRange{{Start: 0, End: 99}, {Start: 200, End: 299}}, false},
		{"bytes=100-199,300-399,500-599", []HTTPRange{{Start: 100, End: 199}, {Start: 300, End: 399}, {Start: 500, End: 599}}, false},

		{"bytes=0-49,100-149,200-", []HTTPRange{{Start: 0, End: 49}, {Start: 100, End: 149}, {Start: 200, End: 1023}}, false},
		{"bytes=-100,200-299", []HTTPRange{{Start: 924, End: 1023}, {Start: 200, End: 299}}, false},

		{"bytes=-2047", []HTTPRange{{Start: 0, End: 1023}}, false},
		{"bytes=0-99,2048-3071", []HTTPRange{{Start: 0, End: 99}}, false},

		{"bytes=1024-2047", nil, true},
		{"bytes=2047-1024", nil, true},

		{"bytes=2047-", nil, true},

		{"bytes=-", nil, true},
		{"", nil, false},

		{"text=0-511", nil, true},
		{"bytes=abc-def", nil, true},

		{"bytes=0-abc", nil, true},
		{"bytes=abc-0", nil, true},

		{"bytes=abc-", nil, true},
		{"bytes=-abc", nil, true},

		{"bytes=abc-def,0-99", nil, true},
		{"bytes=0-99,200-100", nil, true},
	}

	for _, tt := range tests {
		ranges, err := Parse(tt.input, length)

		if tt.throw {
			if err == nil {
				t.Errorf("Parse(%q) should have returned an error", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("Parse(%q) returned error: %v", tt.input, err.Code)
				continue
			}
			if !reflect.DeepEqual(ranges, tt.expected) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, ranges, tt.expected)
			}
		}
	}
}
