/*
 * Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
 * SPDX-License-Identifier: Apache-2.0
 */

package common

import (
	"testing"
)

func TestGetEnvIntOrDefault(t *testing.T) {
	const key = "GAMELIFT_TEST_ENV_INT"
	const defValue = 7

	tests := []struct {
		name  string
		value string
		want  int
	}{
		{name: "valid value", value: "42", want: 42},
		// Exceeds the range of int on every platform, so it must not wrap around.
		{name: "out of range value", value: "99999999999999999999", want: defValue},
		{name: "invalid value", value: "abc", want: defValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(key, tt.value)
			if got := GetEnvIntOrDefault(key, defValue, nil); got != tt.want {
				t.Fatalf("GetEnvIntOrDefault(%q) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}
