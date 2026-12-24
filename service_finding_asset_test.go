package main

import (
	"encoding/json"
	"github.com/ca-risken/core/proto/finding"
	"net/http/httptest"
	"testing"
)

func TestFindingAssetQueryBinding(t *testing.T) {
	cases := []struct {
		name  string
		org   bool
		query string
		view  bool
	}{
		{"project groups", false, "project_id=1001&asset_view=true&from_score=0.8&status=1&sort=finding_count", true},
		{"organization groups", true, "organization_id=1009&asset_view=true&from_score=0.8&status=1&sort=finding_count", true},
		{"project expansion", false, "project_id=1001&asset_view=false&asset_type=Workload&asset_key=Lxxp4l0xeIUsX2i4WZFkXUeuVWGiKO9s-7WA9FDl6U0&asset_project_id=1001", false},
		{"organization expansion", true, "organization_id=1009&asset_view=false&asset_type=Workload&asset_key=Lxxp4l0xeIUsX2i4WZFkXUeuVWGiKO9s-7WA9FDl6U0&asset_project_id=1001", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/?"+c.query, nil)
			var view bool
			var key, typ string
			var project uint32
			if c.org {
				req := &finding.ListFindingForOrgRequest{}
				if err := bindQuery(req, r); err != nil {
					t.Fatal(err)
				}
				view, key, typ, project = req.AssetView, req.AssetKey, req.AssetType, req.AssetProjectId
			} else {
				req := &finding.ListFindingRequest{}
				if err := bindQuery(req, r); err != nil {
					t.Fatal(err)
				}
				view, key, typ, project = req.AssetView, req.AssetKey, req.AssetType, req.AssetProjectId
			}
			if view != c.view {
				t.Fatalf("asset_view=%v", view)
			}
			if !c.view && (key != "Lxxp4l0xeIUsX2i4WZFkXUeuVWGiKO9s-7WA9FDl6U0" || typ != "Workload" || project != 1001) {
				t.Fatalf("expansion filters lost: %s %s %d", typ, key, project)
			}
		})
	}
}
func TestFindingAssetResponseJSON(t *testing.T) {
	cases := []struct {
		name     string
		response any
	}{
		{"project", &finding.ListFindingResponse{Total: 1, TotalFindingCount: 3, Assets: []*finding.FindingAsset{{ProjectId: 1001, AssetType: "VM", AssetKey: "instance", AssetName: "vm", MaxScore: 0.9, FindingCount: 3, DataSources: []string{"google:scc", "example:scanner"}}}}},
		{"organization", &finding.ListFindingForOrgResponse{Total: 1, TotalFindingCount: 3, Assets: []*finding.FindingAsset{{ProjectId: 1001, AssetType: "VM", AssetKey: "instance", AssetName: "vm", MaxScore: 0.9, FindingCount: 3, DataSources: []string{"google:scc", "example:scanner"}}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(c.response)
			if err != nil {
				t.Fatal(err)
			}
			var body struct {
				Total             int    `json:"total"`
				TotalFindingCount uint64 `json:"total_finding_count"`
				Assets            []struct {
					Sources []string `json:"data_sources"`
					Key     string   `json:"asset_key"`
					Count   int      `json:"finding_count"`
					Project int      `json:"project_id"`
				} `json:"assets"`
			}
			if err := json.Unmarshal(b, &body); err != nil {
				t.Fatal(err)
			}
			if body.TotalFindingCount != 3 || body.Total != 1 || len(body.Assets) != 1 ||
				len(body.Assets[0].Sources) != 2 || body.Assets[0].Sources[0] != "google:scc" || body.Assets[0].Sources[1] != "example:scanner" ||
				body.Assets[0].Key != "instance" || body.Assets[0].Count != 3 || body.Assets[0].Project != 1001 {
				t.Fatalf("unexpected response: %s", b)
			}
		})
	}
}

func TestAssessmentSortQueryValidation(t *testing.T) {
	cases := []struct {
		name      string
		org       bool
		direction string
	}{
		{"project descending", false, "desc"}, {"organization descending", true, "desc"},
		{"project ascending", false, "asc"}, {"organization ascending", true, "asc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/?project_id=1001&organization_id=1009&asset_view=true&sort=risk_information&direction="+tc.direction, nil)
			if tc.org {
				req := &finding.ListFindingForOrgRequest{}
				if err := bindQuery(req, r); err != nil {
					t.Fatal(err)
				}
				if err := req.Validate(); err != nil {
					t.Fatal(err)
				}
				if req.Sort != "risk_information" || req.Direction != tc.direction {
					t.Fatal("sort parameters lost")
				}
			} else {
				req := &finding.ListFindingRequest{}
				if err := bindQuery(req, r); err != nil {
					t.Fatal(err)
				}
				if err := req.Validate(); err != nil {
					t.Fatal(err)
				}
				if req.Sort != "risk_information" || req.Direction != tc.direction {
					t.Fatal("sort parameters lost")
				}
			}
		})
	}
}
