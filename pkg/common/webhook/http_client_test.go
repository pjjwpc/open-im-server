// Copyright © 2023 OpenIM. All rights reserved.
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

package webhook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openimsdk/open-im-server/v3/pkg/callbackstruct"
	"github.com/openimsdk/open-im-server/v3/pkg/common/config"
	"github.com/stretchr/testify/require"
)

type testCallbackReq struct{}

func (testCallbackReq) GetCallbackCommand() string { return "test" }

func TestSyncPostAuthorizationAndBusinessRejection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		_ = json.NewEncoder(w).Encode(callbackstruct.CommonCallbackResp{
			ActionCode: 0,
			ErrCode:    1900001007,
			ErrMsg:     "rejected",
			NextCode:   callbackstruct.Next,
		})
	}))
	defer server.Close()

	client := NewWebhookClient(server.URL, "Bearer secret")
	err := client.SyncPost(context.Background(), "test", testCallbackReq{},
		&callbackstruct.CommonCallbackResp{}, &config.BeforeConfig{Timeout: 1, FailedContinue: true})
	require.Error(t, err)
}

func TestSyncPostFailedContinueOnInvalidResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	defer server.Close()

	client := NewWebhookClient(server.URL)
	err := client.SyncPost(context.Background(), "test", testCallbackReq{},
		&callbackstruct.CommonCallbackResp{}, &config.BeforeConfig{Timeout: 1, FailedContinue: true})
	require.NoError(t, err)
}
