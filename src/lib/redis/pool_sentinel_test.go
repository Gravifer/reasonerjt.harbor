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

package redis

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRedis is a minimal RESP server. It records the AUTH commands it receives,
// answers SENTINEL get-master-addr-by-name with masterAddr and OK to anything else.
type fakeRedis struct {
	ln         net.Listener
	masterAddr string

	mu    sync.Mutex
	auths [][]string
}

func newFakeRedis(t *testing.T, masterAddr string) *fakeRedis {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	f := &fakeRedis{ln: ln, masterAddr: masterAddr}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	return f
}

func (f *fakeRedis) addr() string { return f.ln.Addr().String() }

func (f *fakeRedis) authCommands() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.auths) == 0 {
		return nil
	}
	return append([][]string{}, f.auths...)
}

func (f *fakeRedis) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		cmd, err := readCommand(r)
		if err != nil {
			return
		}
		switch strings.ToUpper(cmd[0]) {
		case "AUTH":
			f.mu.Lock()
			f.auths = append(f.auths, cmd[1:])
			f.mu.Unlock()
			_, err = conn.Write([]byte("+OK\r\n"))
		case "SENTINEL":
			host, port, _ := net.SplitHostPort(f.masterAddr)
			_, err = fmt.Fprintf(conn, "*2\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(host), host, len(port), port)
		case "PING":
			_, err = conn.Write([]byte("+PONG\r\n"))
		default:
			_, err = conn.Write([]byte("+OK\r\n"))
		}
		if err != nil {
			return
		}
	}
}

// readCommand reads one RESP array of bulk strings.
func readCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("unexpected line %q", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil {
		return nil, err
	}
	cmd := make([]string, 0, n)
	for range n {
		if _, err := r.ReadString('\n'); err != nil { // $<len>
			return nil, err
		}
		arg, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		cmd = append(cmd, strings.TrimSuffix(arg, "\r\n"))
	}
	return cmd, nil
}

func TestGetRedisPool_SentinelCredentials(t *testing.T) {
	testCases := []struct {
		name          string
		userinfo      string
		query         string
		sentinelAuths [][]string
		masterAuths   [][]string
	}{
		{
			name:          "no credentials",
			sentinelAuths: nil,
			masterAuths:   nil,
		},
		{
			name:          "master password only",
			userinfo:      ":mpass@",
			sentinelAuths: nil,
			masterAuths:   [][]string{{"mpass"}},
		},
		{
			name:          "master and sentinel ACL users",
			userinfo:      "muser:mpass@",
			query:         "?sentinel_username=suser&sentinel_password=spass",
			sentinelAuths: [][]string{{"suser", "spass"}},
			masterAuths:   [][]string{{"muser", "mpass"}},
		},
		{
			name:          "sentinel password only, not sent to the master",
			query:         "?sentinel_password=spass",
			sentinelAuths: [][]string{{"spass"}},
			masterAuths:   nil,
		},
	}
	for i, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			master := newFakeRedis(t, "")
			sntnl := newFakeRedis(t, master.addr())

			rawURL := fmt.Sprintf("redis+sentinel://%s%s/mymaster%s", tc.userinfo, sntnl.addr(), tc.query)
			pool, err := GetRedisPool(fmt.Sprintf("sentinel-credentials-%d", i), rawURL, nil)
			require.NoError(t, err)

			conn := pool.Get()
			defer conn.Close()
			_, err = conn.Do("PING")
			require.NoError(t, err)

			assert.Equal(t, tc.sentinelAuths, sntnl.authCommands())
			assert.Equal(t, tc.masterAuths, master.authCommands())
		})
	}
}

func TestGetRedisPool_SentinelPasswordNotLeaked(t *testing.T) {
	_, err := GetRedisPool("sentinel-pool-leak", "redis+sentinel://:secret_pwd@127.0.0.1:26379?sentinel_password=sentinel_secret", nil)
	assert.Error(t, err)
	assert.NotContains(t, err.Error(), "secret_pwd")
	assert.NotContains(t, err.Error(), "sentinel_secret")
}
