package cliflags

import (
	"encoding/json"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestOnErrorsFlag_String(t *testing.T) {
	tests := []struct {
		name     string
		flag     OnErrorsFlag
		expected string
	}{
		{
			name:     "stop",
			flag:     OnErrorsStop,
			expected: "stop",
		},
		{
			name:     "continue",
			flag:     OnErrorsNeverStop,
			expected: "continue",
		},
		{
			name:     "stop after 5 errors",
			flag:     OnErrorsFlag(5),
			expected: "5",
		},
		{
			name:     "stop after 10 errors",
			flag:     OnErrorsFlag(10),
			expected: "10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.flag.String()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestOnErrorsFlag_Set(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    OnErrorsFlag
		expectError bool
	}{
		{
			name:     "stop",
			input:    "stop",
			expected: OnErrorsStop,
		},
		{
			name:     "Stop (case insensitive)",
			input:    "Stop",
			expected: OnErrorsStop,
		},
		{
			name:     "STOP (case insensitive)",
			input:    "STOP",
			expected: OnErrorsStop,
		},
		{
			name:     "continue",
			input:    "continue",
			expected: OnErrorsNeverStop,
		},
		{
			name:     "Continue (case insensitive)",
			input:    "Continue",
			expected: OnErrorsNeverStop,
		},
		{
			name:     "CONTINUE (case insensitive)",
			input:    "CONTINUE",
			expected: OnErrorsNeverStop,
		},
		{
			name:     "numeric value 5",
			input:    "5",
			expected: OnErrorsFlag(5),
		},
		{
			name:     "numeric value 10",
			input:    "10",
			expected: OnErrorsFlag(10),
		},
		{
			name:        "invalid value",
			input:       "invalid",
			expectError: true,
		},
		{
			name:        "empty string",
			input:       "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var flag OnErrorsFlag
			err := flag.Set(tt.input)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, flag)
			}
		})
	}
}

func TestOnErrorsFlag_JSONMarshaling(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expected     string
		canUnmarshal bool
	}{
		{
			name:         "stop",
			input:        "stop",
			expected:     `"stop"`,
			canUnmarshal: true,
		},
		{
			name:         "continue",
			input:        "continue",
			expected:     `"continue"`,
			canUnmarshal: true,
		},
		{
			name:         "numeric value 5",
			input:        "5",
			expected:     `"5"`,
			canUnmarshal: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var flag OnErrorsFlag
			err := flag.Set(tt.input)
			require.NoError(t, err)

			// Test marshaling
			data, err := json.Marshal(flag)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, string(data))

			// Test unmarshaling
			if tt.canUnmarshal {
				var flag2 OnErrorsFlag
				err = json.Unmarshal(data, &flag2)
				require.NoError(t, err)
				assert.Equal(t, flag, flag2)
			}
		})
	}
}

func TestOnErrorsFlag_YAMLMarshaling(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expected     string
		canUnmarshal bool
	}{
		{
			name:         "stop",
			input:        "stop",
			expected:     "stop\n",
			canUnmarshal: true,
		},
		{
			name:         "continue",
			input:        "continue",
			expected:     "continue\n",
			canUnmarshal: true,
		},
		{
			name:         "numeric value 5",
			input:        "5",
			expected:     "\"5\"\n",
			canUnmarshal: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var flag OnErrorsFlag
			err := flag.Set(tt.input)
			require.NoError(t, err)

			// Test marshaling
			data, err := yaml.Marshal(flag)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, string(data))

			// Test unmarshaling
			if tt.canUnmarshal {
				var flag2 OnErrorsFlag
				err = yaml.Unmarshal(data, &flag2)
				require.NoError(t, err)
				assert.Equal(t, flag, flag2)
			}
		})
	}
}

func TestOnErrorsFlag_TOMLMarshaling(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		tomlData     string
		expected     OnErrorsFlag
		canUnmarshal bool
	}{
		{
			name:         "stop",
			input:        "stop",
			tomlData:     `on-errors = 'stop'`,
			expected:     OnErrorsStop,
			canUnmarshal: true,
		},
		{
			name:         "continue",
			input:        "continue",
			tomlData:     `on-errors = 'continue'`,
			expected:     OnErrorsNeverStop,
			canUnmarshal: true,
		},
		{
			name:         "numeric value 5",
			input:        "5",
			tomlData:     `on-errors = '5'`,
			expected:     OnErrorsFlag(5),
			canUnmarshal: true,
		},
		{
			name:         "numeric value 10",
			input:        "10",
			tomlData:     `on-errors = '10'`,
			expected:     OnErrorsFlag(10),
			canUnmarshal: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test unmarshaling from TOML
			type Config struct {
				OnErrors OnErrorsFlag `toml:"on-errors"`
			}

			if tt.canUnmarshal {
				var cfg Config
				err := toml.Unmarshal([]byte(tt.tomlData), &cfg)
				require.NoError(t, err, "Failed to unmarshal TOML")
				assert.Equal(t, tt.expected, cfg.OnErrors, "Unmarshaled value doesn't match expected")

				// Verify round-trip: marshal back and unmarshal again
				data, err := toml.Marshal(cfg)
				require.NoError(t, err, "Failed to marshal to TOML")

				var cfg2 Config
				err = toml.Unmarshal(data, &cfg2)
				require.NoError(t, err, "Failed to unmarshal TOML round-trip")
				assert.Equal(t, cfg.OnErrors, cfg2.OnErrors, "Round-trip value doesn't match")
			}
		})
	}
}

func TestOnErrorsFlag_TextMarshaling(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expected     string
		canUnmarshal bool
	}{
		{
			name:         "stop",
			input:        "stop",
			expected:     "stop",
			canUnmarshal: true,
		},
		{
			name:         "continue",
			input:        "continue",
			expected:     "continue",
			canUnmarshal: true,
		},
		{
			name:         "numeric value 5",
			input:        "5",
			expected:     "5",
			canUnmarshal: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var flag OnErrorsFlag
			err := flag.Set(tt.input)
			require.NoError(t, err)

			// Test marshaling
			data, err := flag.MarshalText()
			require.NoError(t, err)
			assert.Equal(t, tt.expected, string(data))

			// Test unmarshaling
			if tt.canUnmarshal {
				var flag2 OnErrorsFlag
				err = flag2.UnmarshalText(data)
				require.NoError(t, err)
				assert.Equal(t, flag, flag2)
			}
		})
	}
}

func TestOnErrorsFlag_Type(t *testing.T) {
	var flag OnErrorsFlag
	assert.Equal(t, "OnErrorsFlag", flag.Type())
}
