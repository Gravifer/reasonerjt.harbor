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

import "net/url"

const (
	// SentinelUsernameParam is the query parameter of a redis+sentinel URL holding
	// the username used to authenticate against the sentinels.
	SentinelUsernameParam = "sentinel_username"
	// SentinelPasswordParam is the query parameter of a redis+sentinel URL holding
	// the password used to authenticate against the sentinels.
	SentinelPasswordParam = "sentinel_password"

	redactedValue = "xxxxx"
)

// RedactURL returns the redis URL as a string with every password masked: the one in
// the user info, as url.URL.Redacted does, and the sentinel password passed as
// a query parameter.
func RedactURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	q := u.Query()
	if _, ok := q[SentinelPasswordParam]; !ok {
		return u.Redacted()
	}
	ru := *u
	q.Set(SentinelPasswordParam, redactedValue)
	ru.RawQuery = q.Encode()
	return ru.Redacted()
}
