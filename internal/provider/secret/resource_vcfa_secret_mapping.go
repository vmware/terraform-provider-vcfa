// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"unicode/utf8"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
)

func secretID(project, namespace, name, separator string) string {
	return common.SupervisorNamespaceObjectID(project, namespace, name, separator)
}

func parseSecretID(id, separator string) (project, namespace, name string, err error) {
	return common.ParseSupervisorNamespaceObjectID(id, separator)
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
