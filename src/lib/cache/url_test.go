// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cache

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedactURL(t *testing.T) {
	u, err := url.Parse("redis+sentinel://muser:mpass@host1:26379/mymaster/1?sentinel_username=suser&sentinel_password=spass")
	require.NoError(t, err)
	s := RedactURL(u)
	assert.NotContains(t, s, "mpass")
	assert.NotContains(t, s, "spass")
	assert.Contains(t, s, "sentinel_username=suser")
	// the URL itself is left untouched
	assert.Equal(t, "spass", u.Query().Get("sentinel_password"))

	u, err = url.Parse("redis://:pass@host1:6379/0?idle_timeout_seconds=30")
	require.NoError(t, err)
	assert.Equal(t, u.Redacted(), RedactURL(u))

	assert.Equal(t, "", RedactURL(nil))
}
