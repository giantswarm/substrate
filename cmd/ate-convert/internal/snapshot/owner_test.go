// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package snapshot

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeTar(t *testing.T, path string, entries []*tar.Header, bodies map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range entries {
		require.NoError(t, tw.WriteHeader(h))
		if body, ok := bodies[h.Name]; ok {
			_, err := tw.Write([]byte(body))
			require.NoError(t, err)
		}
	}
	require.NoError(t, tw.Close())
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o600))
}

func TestChownTarGivesEveryEntryTheOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "durable-dir-data.tar")
	writeTar(t, path, []*tar.Header{
		{Name: "./", Typeflag: tar.TypeDir, Mode: 0o755, Uname: "root", Gname: "root"},
		{Name: "kagent/", Typeflag: tar.TypeDir, Mode: 0o700},
		{Name: "kagent/state", Typeflag: tar.TypeReg, Mode: 0o600, Size: 5},
		{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "kagent/state"},
	}, map[string]string{"kagent/state": "hello"})

	require.NoError(t, chownTar(path, Owner{UID: 65532, GID: 65532}))

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()
	tr := tar.NewReader(f)
	var names []string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		names = append(names, h.Name)
		require.Equal(t, [4]any{65532, 65532, "", ""}, [4]any{h.Uid, h.Gid, h.Uname, h.Gname}, h.Name)
		switch h.Name {
		case "kagent/state":
			body, err := io.ReadAll(tr)
			require.NoError(t, err)
			require.Equal(t, "hello", string(body))
			require.Equal(t, int64(0o600), h.Mode)
		case "link":
			require.Equal(t, "kagent/state", h.Linkname)
		}
	}
	require.Equal(t, []string{"./", "kagent/", "kagent/state", "link"}, names)
}

func TestParseOwner(t *testing.T) {
	o, err := ParseOwner("65532:65532")
	require.NoError(t, err)
	require.Equal(t, Owner{UID: 65532, GID: 65532}, *o)
	for _, bad := range []string{"65532", "a:1", "1:-1", ""} {
		_, err := ParseOwner(bad)
		require.Error(t, err, bad)
	}
}
