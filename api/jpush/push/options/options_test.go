// Copyright 2026 cavlabs/jiguang-sdk-go authors.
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

package options

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/cavlabs/jiguang-sdk-go/jiguang"
)

func TestVivoChannelOptionsJSON(t *testing.T) {
	tests := []struct {
		name string
		vivo ThirdPartyChannelOptions
		want string
	}{
		{
			name: "template with variables",
			vivo: ThirdPartyChannelOptions{
				VivoPushType:      jiguang.Int(4),
				VivoTemplateID:    "order",
				VivoTemplateParam: map[string]interface{}{"order_no": "001"},
			},
			want: `{"vivo_push_type":4,"vivo_template_id":"order","vivo_template_param":{"order_no":"001"}}`,
		},
		{
			name: "template without variables",
			vivo: ThirdPartyChannelOptions{VivoPushType: jiguang.Int(4), VivoTemplateID: "welcome"},
			want: `{"vivo_push_type":4,"vivo_template_id":"welcome"}`,
		},
		{
			name: "live notification",
			vivo: ThirdPartyChannelOptions{
				VivoPushType:    jiguang.Int(7),
				NotifyID:        jiguang.Int(123456),
				VivoLiveMessage: map[string]interface{}{"version": 1},
			},
			want: `{"vivo_push_type":7,"notify_id":123456,"vivo_liveMessage":{"version":1}}`,
		},
		{
			name: "explicit default reminder",
			vivo: ThirdPartyChannelOptions{ReminderLevel: jiguang.Int(0)},
			want: `{"reminderLevel":0}`,
		},
		{
			name: "silent reminder",
			vivo: ThirdPartyChannelOptions{ReminderLevel: jiguang.Int(1)},
			want: `{"reminderLevel":1}`,
		},
		{
			name: "omit unset fields",
			vivo: ThirdPartyChannelOptions{Distribution: "ospush"},
			want: `{"distribution":"ospush"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(Options{
				Classification:    jiguang.Int(1),
				ThirdPartyChannel: &ThirdPartyChannel{Vivo: &tt.vivo},
			})
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]interface{}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			expected := `{"classification":1,"third_party_channel":{"vivo":` + tt.want + `}}`
			if err := json.Unmarshal([]byte(expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %s", data, expected)
			}
		})
	}
}
