package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ca-risken/core/proto/iam"
	iammocks "github.com/ca-risken/core/proto/iam/mocks"
	"github.com/ca-risken/core/proto/org_iam"
	orgiammocks "github.com/ca-risken/core/proto/org_iam/mocks"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/mock"
)

func TestQueryAuthorization(t *testing.T) {
	scopes := []struct {
		name         string
		organization bool
		token        bool
	}{
		{name: "project user"},
		{name: "project token", token: true},
		{name: "organization user", organization: true},
		{name: "organization token", organization: true, token: true},
	}
	for _, scope := range scopes {
		t.Run(scope.name, func(t *testing.T) {
			key, alias := "project_id", "project_ID"
			path := "/api/v1/alert/list-alert"
			u := &requestUser{userID: 1}
			if scope.organization {
				key, alias = "organization_id", "organization_ID"
				path = "/api/v1/organization-iam/list-role"
			}
			if scope.token {
				u = &requestUser{accessTokenID: 1, accessTokenProjectID: 1074}
				if scope.organization {
					u = &requestUser{orgAccessTokenID: 1, orgAccessTokenOrgID: 1074}
				}
			}
			cases := []struct {
				name       string
				input      string
				wantStatus int
			}{
				{name: "authorized", input: key + "=1074", wantStatus: http.StatusOK},
				{name: "unauthorized", input: key + "=1001", wantStatus: http.StatusForbidden},
				{name: "mixed-case duplicate", input: key + "=1074&" + alias + "=1001", wantStatus: http.StatusForbidden},
			}
			for _, tt := range cases {
				t.Run(tt.name, func(t *testing.T) {
					iamClient := iammocks.NewIAMServiceClient(t)
					orgClient := orgiammocks.NewOrgIAMServiceClient(t)
					iamClient.On("IsAuthorized", mock.Anything, mock.MatchedBy(func(req *iam.IsAuthorizedRequest) bool {
						return req.ProjectId == 1074
					})).Return(&iam.IsAuthorizedResponse{Ok: true}, nil).Maybe()
					iamClient.On("IsAuthorized", mock.Anything, mock.MatchedBy(func(req *iam.IsAuthorizedRequest) bool {
						return req.ProjectId == 1001
					})).Return(&iam.IsAuthorizedResponse{Ok: false}, nil).Maybe()
					iamClient.On("IsAuthorizedToken", mock.Anything, mock.Anything).Return(&iam.IsAuthorizedTokenResponse{Ok: true}, nil).Maybe()
					orgClient.On("IsAuthorizedOrg", mock.Anything, mock.MatchedBy(func(req *org_iam.IsAuthorizedOrgRequest) bool {
						return req.OrganizationId == 1074
					})).Return(&org_iam.IsAuthorizedOrgResponse{Ok: true}, nil).Maybe()
					orgClient.On("IsAuthorizedOrg", mock.Anything, mock.MatchedBy(func(req *org_iam.IsAuthorizedOrgRequest) bool {
						return req.OrganizationId == 1001
					})).Return(&org_iam.IsAuthorizedOrgResponse{Ok: false}, nil).Maybe()
					orgClient.On("IsAuthorizedOrgToken", mock.Anything, mock.Anything).Return(&org_iam.IsAuthorizedOrgTokenResponse{Ok: true}, nil).Maybe()
					svc := &gatewayService{iamClient: iamClient, org_iamClient: orgClient}
					wrap := svc.authzWithProject
					if scope.organization {
						wrap = svc.authzWithOrg
					}
					req := httptest.NewRequest(http.MethodGet, path+"?"+tt.input, nil)
					req = req.WithContext(context.WithValue(req.Context(), userKey, u))
					rec := httptest.NewRecorder()
					called := false
					wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						called = true
						got := struct {
							ProjectID      uint32 `json:"project_id"`
							OrganizationID uint32 `json:"organization_id"`
						}{}
						if err := bind(&got, r); err != nil {
							t.Fatalf("failed to bind authorized request: %v", err)
						}
						id := got.ProjectID
						if scope.organization {
							id = got.OrganizationID
						}
						if diff := cmp.Diff(uint32(1074), id); diff != "" {
							t.Fatalf("unauthorized scope reached data handler (-want +got):\n%s", diff)
						}
						w.WriteHeader(http.StatusOK)
					})).ServeHTTP(rec, req)
					if diff := cmp.Diff(tt.wantStatus, rec.Code); diff != "" {
						t.Fatalf("unexpected HTTP status (-want +got):\n%s", diff)
					}
					if diff := cmp.Diff(tt.wantStatus == http.StatusOK, called); diff != "" {
						t.Fatalf("unexpected data handler invocation (-want +got):\n%s", diff)
					}
				})
			}
		})
	}
}
