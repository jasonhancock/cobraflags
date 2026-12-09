package postgresql

import (
	"strconv"
	"testing"

	"github.com/spf13/pflag"

	"github.com/stretchr/testify/require"
)

func TestOptions(t *testing.T) {
	tests := []struct {
		prefix       string
		expectedFlag string
		expectedEnv  string
	}{
		{"", "db", "DB"},
		{"PreFix", "prefix-db", "PREFIX_DB"},
	}

	for _, tt := range tests {
		t.Run(tt.prefix, func(t *testing.T) {
			o := options{prefix: tt.prefix}

			require.Equal(t, o.flagName("db"), tt.expectedFlag)
			require.Equal(t, o.envName("DB"), tt.expectedEnv)
		})
	}
}

func TestDefaultPort(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		flag     string
		expected int
	}{
		{"default", nil, "db-port", DefaultPort},
		{"override", []Option{WithDefaultPort(5433)}, "db-port", 5433},
		{"override with prefix", []Option{WithPrefix("analytics"), WithDefaultPort(5433)}, "analytics-db-port", 5433},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
			c := NewConfig(fs, tt.opts...)
			require.NoError(t, fs.Parse(nil))

			f := fs.Lookup(tt.flag)
			require.NotNil(t, f)
			require.Equal(t, strconv.Itoa(tt.expected), f.DefValue)
			require.Equal(t, tt.expected, c.Port)
		})
	}
}
