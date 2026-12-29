// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// secretID joins the placement of a Secret into its ID with the import separator.
func secretID(project, namespace, name, separator string) string {
	return strings.Join([]string{project, namespace, name}, separator)
}

// parseSecretID splits an ID of the form project<sep>namespace<sep>name. The name may contain
// the separator (Secret names may contain '.'), so the split stops after the namespace.
func parseSecretID(id, separator string) (project, namespace, name string, err error) {
	parts := strings.SplitN(id, separator, 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("expected an ID of the form project%snamespace%sname, got %q", separator, separator, id)
	}
	return parts[0], parts[1], parts[2], nil
}

// buildDataPatch returns the JSON merge patch that replaces the whole data of a Secret: every key
// in desired, base64-encoded, and null for each key on the server that is not in desired.
func buildDataPatch(desired map[string]string, serverKeys []string) ([]byte, error) {
	data := map[string]any{}
	for _, key := range serverKeys {
		if _, ok := desired[key]; !ok {
			data[key] = nil
		}
	}
	for key, value := range desired {
		data[key] = base64.StdEncoding.EncodeToString([]byte(value))
	}
	return json.Marshal(map[string]any{"data": data})
}

// encodeSecretData turns data_wo into the bytes of a Secret's data. The typed client sends them
// base64-encoded in data.
func encodeSecretData(desired map[string]string) map[string][]byte {
	out := make(map[string][]byte, len(desired))
	for key, value := range desired {
		out[key] = []byte(value)
	}
	return out
}

// decodeSecretData turns the data of a Secret, already base64-decoded by the client, into
// strings. A value that is not valid UTF-8 is an error naming the key.
func decodeSecretData(data map[string][]byte) (map[string]string, error) {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make(map[string]string, len(data))
	for _, key := range keys {
		if !utf8.Valid(data[key]) {
			return nil, fmt.Errorf("the value of key %q is not valid UTF-8 text; binary Secret values are not supported", key)
		}
		out[key] = string(data[key])
	}
	return out, nil
}

// keysOf returns the keys of a Secret's data.
func keysOf(data map[string][]byte) []string {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
