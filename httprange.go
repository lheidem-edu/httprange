package httprange

import (
	"strconv"
	"strings"
	"unicode"
)

type HTTPRange struct {
	Start int64
	End   int64
}

type HTTPRangeError struct {
	Code    string
	Message string
}

func IsNumeric(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func Parse(s string, length int64) ([]HTTPRange, *HTTPRangeError) {
	if s == "" {
		return nil, nil
	}

	// Validate that the value starts with "bytes="
	if !strings.HasPrefix(s, "bytes=") {
		return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
	}

	// Extract the range specification after "bytes="
	spec := s[len("bytes="):]
	if spec == "" {
		return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
	}

	parts := strings.Split(spec, ",")
	ranges := make([]HTTPRange, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		var start, end int64

		if strings.HasPrefix(part, "-") {
			// Handle suffix-length range
			suffix := strings.TrimSpace(part[1:])

			// Validate that the suffix-length is not empty and contains only numeric characters
			if suffix == "" || !IsNumeric(suffix) {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			l, err := strconv.ParseInt(suffix, 10, 64)
			if err != nil {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			// Validate that the suffix-length is a positive non-zero integer
			if l <= 0 {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			// Adjust start and end based on the suffix-length
			if l >= length {
				start = 0
			} else {
				start = length - l
			}
			end = length - 1

			ranges = append(ranges, HTTPRange{Start: start, End: end})
			continue
		}

		// Split the part into first-byte-pos and last-byte-pos
		dash := strings.Index(part, "-")
		if dash == -1 {
			return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
		}

		first := strings.TrimSpace(part[:dash])
		last := strings.TrimSpace(part[dash+1:])

		// Validate that first-byte-pos is not empty and contains only numeric characters
		if first == "" || !IsNumeric(first) {
			return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
		}

		start, err := strconv.ParseInt(first, 10, 64)
		if err != nil {
			return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
		}

		// Validate that first-byte-pos is a non-negative integer
		if start < 0 {
			return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
		}

		if last == "" {
			// If last-byte-pos is not specified, set it to the end of the file
			end = length - 1
		} else {
			// Validate that last-byte-pos contains only numeric characters
			if !IsNumeric(last) {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			end, err = strconv.ParseInt(last, 10, 64)
			if err != nil {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			// Validate that last-byte-pos is a non-negative integer
			if end < 0 {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}

			// Validate that last-byte-pos is greater than first-byte-pos
			if end < start {
				return nil, &HTTPRangeError{Code: "ERR_INVALID_RANGE", Message: "Invalid range header format."}
			}
		}

		// Adjust end if it exceeds the total length
		if end >= length {
			end = length - 1
		}

		// Include only ranges that overlap with the file length
		if start < length {
			ranges = append(ranges, HTTPRange{Start: start, End: end})
		}
	}

	// Validate that at least one range is satisfiable
	if len(ranges) == 0 {
		return nil, &HTTPRangeError{Code: "ERR_UNSATISFIABLE", Message: "Requested range not satisfiable."}
	}

	return ranges, nil
}
