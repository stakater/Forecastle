package wrappers

import (
	"reflect"
	"testing"
)

func TestMakeMap(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  map[string]string
	}{
		{
			name:  "WithKeyValuePairs",
			value: "key1:value1,key2:value2",
			want:  map[string]string{"key1": "value1", "key2": "value2"},
		},
		{
			name:  "WithColonInValue",
			value: "url:https://example.com",
			want:  map[string]string{"url": "https://example.com"},
		},
		{
			name:  "WithEntryMissingColon",
			value: "key1:value1,invalid",
			want:  map[string]string{"key1": "value1"},
		},
		{
			name:  "WithTrailingComma",
			value: "key1:value1,",
			want:  map[string]string{"key1": "value1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := makeMap(tt.value); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("makeMap() = %v, want %v", got, tt.want)
			}
		})
	}
}
