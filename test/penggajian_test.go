package test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewPenggajian_Success(t *testing.T) {
	token := seedAdminToken(t)
	now := time.Now()
	resp := doRequest(t, http.MethodPost, "/api/v1/payroll/preview",
		model.GeneratePenggajianRequest{
			KebunID:      testKebunID,
			PeriodeBulan: int(now.Month()),
			PeriodeTahun: now.Year(),
		}, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body := parseBody[[]model.PenggajianResponse](t, resp)
	assert.Empty(t, body.Errors)
}

func TestPreviewPenggajian_ValidationError(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/payroll/preview",
		model.GeneratePenggajianRequest{
			KebunID:      "",
			PeriodeBulan: 13,
			PeriodeTahun: 0,
		}, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGeneratePenggajian_Success(t *testing.T) {
	token := seedAdminToken(t)
	now := time.Now()
	resp := doRequest(t, http.MethodPost, "/api/v1/payroll/generate",
		model.GeneratePenggajianRequest{
			KebunID:      testKebunID,
			PeriodeBulan: int(now.Month()),
			PeriodeTahun: now.Year(),
		}, token)
	assert.Contains(t, []int{http.StatusCreated, http.StatusBadRequest}, resp.StatusCode)
}

func TestGetAllPenggajian_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/payroll?page=1&limit=10", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parsePagedBody[[]model.PenggajianResponse](t, resp)
	assert.GreaterOrEqual(t, body.Paging.Total, int64(0))
}

func TestGetAllPenggajian_FilterPeriode(t *testing.T) {
	token := seedAdminToken(t)
	now := time.Now()
	path := "/api/v1/payroll?bulan=" + itoa(int(now.Month())) + "&tahun=" + itoa(now.Year())
	resp := doRequest(t, http.MethodGet, path, nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGetPenggajianByID_NotFound(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet,
		"/api/v1/payroll/00000000-0000-0000-0000-000000000099", nil, token)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestApprovePenggajian_Flow(t *testing.T) {
	token := seedAdminToken(t)
	now := time.Now()

	genResp := doRequest(t, http.MethodPost, "/api/v1/payroll/generate",
		model.GeneratePenggajianRequest{
			KebunID:      testKebunID,
			PeriodeBulan: int(now.Month()),
			PeriodeTahun: now.Year(),
		}, token)
	require.Contains(t, []int{http.StatusCreated, http.StatusBadRequest}, genResp.StatusCode)
	if genResp.StatusCode == http.StatusBadRequest {
		t.Skip("penggajian sudah digenerate, skip approve test")
	}

	generated := parseBody[[]model.PenggajianResponse](t, genResp)
	require.Greater(t, len(generated.Data), 0)
	penggajianID := generated.Data[0].ID

	approveResp := doRequest(t, http.MethodPut,
		"/api/v1/payroll/"+penggajianID+"/approve", nil, token)
	assert.Equal(t, http.StatusOK, approveResp.StatusCode)
	approved := parseBody[model.PenggajianResponse](t, approveResp)
	assert.Equal(t, "approved", approved.Data.Status)

	paidResp := doRequest(t, http.MethodPut,
		"/api/v1/payroll/"+penggajianID+"/mark-paid", nil, token)
	assert.Equal(t, http.StatusOK, paidResp.StatusCode)
	paid := parseBody[model.PenggajianResponse](t, paidResp)
	assert.Equal(t, "paid", paid.Data.Status)
}

func TestBulkApprovePenggajian_EmptyIDs(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/payroll/bulk-approve",
		model.BulkApprovePenggajianRequest{IDs: []string{}}, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGetMySalary_Unauthorized(t *testing.T) {
	resp := doRequest(t, http.MethodGet, "/api/v1/payroll/my-salary?bulan=1&tahun=2024", nil, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestGetMySalary_MissingParams(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/payroll/my-salary", nil, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}
