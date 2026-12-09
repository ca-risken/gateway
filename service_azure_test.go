package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ca-risken/core/proto/iam"
	iammocks "github.com/ca-risken/core/proto/iam/mocks"
	"github.com/ca-risken/datasource-api/proto/azure"
	azuremocks "github.com/ca-risken/datasource-api/proto/azure/mocks"
	"github.com/stretchr/testify/mock"
)

func TestInvokeScanAzureRoute(t *testing.T) {
	iamMock := iammocks.NewIAMServiceClient(t)
	iamMock.On("GetUser", mock.Anything, &iam.GetUserRequest{Sub: "sub"}).
		Return(&iam.GetUserResponse{User: &iam.User{UserId: 10}}, nil).Once()
	iamMock.On("IsAuthorized", mock.Anything, &iam.IsAuthorizedRequest{
		UserId:       10,
		ProjectId:    1,
		ActionName:   "azure/invoke-scan-azure",
		ResourceName: "azure/resource_any",
	}).Return(&iam.IsAuthorizedResponse{Ok: true}, nil).Once()
	azureMock := azuremocks.NewAzureServiceClient(t)
	azureMock.On("InvokeScanAzure", mock.Anything, &azure.InvokeScanAzureRequest{
		ProjectId:         1,
		AzureId:           2,
		AzureDataSourceId: 3,
	}).Return(&azure.Empty{}, nil).Once()
	svc := &gatewayService{
		uidHeader:   "X-User-ID",
		iamClient:   iamMock,
		azureClient: azureMock,
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/azure/invoke-scan-azure/", strings.NewReader(
		`{"project_id":1,"azure_id":2,"azure_data_source_id":3}`,
	))
	req.Header.Set(svc.uidHeader, "sub")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-XSRF-TOKEN", "csrf-token")
	req.AddCookie(&http.Cookie{Name: XSRF_TOKEN, Value: "csrf-token"})
	rec := httptest.NewRecorder()

	newRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
}
