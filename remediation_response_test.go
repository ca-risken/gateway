package main

import (
	"encoding/json"
	"github.com/ca-risken/core/proto/finding"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"testing"
)

func TestRemediationSourceResponse(t *testing.T) {
	cases := []struct {
		name    string
		sources []string
	}{{"multiple sources", []string{"aws:access-analyzer", "aws:cloudsploit"}}, {"single source", []string{"google:scc"}}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			payload, err := proto.Marshal(&finding.ListFindingResponse{Packages: []*finding.FindingPackage{{WorkType: "access_policy", FindingCount: 3, DataSources: c.sources}}})
			require.NoError(t, err)
			var response finding.ListFindingResponse
			require.NoError(t, proto.Unmarshal(payload, &response))
			raw, err := json.Marshal(&response)
			require.NoError(t, err)
			var decoded struct {
				Packages []struct {
					DataSources []string `json:"data_sources"`
				} `json:"packages"`
			}
			require.NoError(t, json.Unmarshal(raw, &decoded))
			require.Equal(t, c.sources, decoded.Packages[0].DataSources)
		})
	}
}
