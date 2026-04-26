package test

import (
	"net/http"
	"testing"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testJenisAktivitasID = "00000000-0000-0000-0000-000000000002"

func TestCreateAktivitas_Success(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/aktivitas", model.CreateAktivitasRequest{
		KebunID:          testKebunID,
		JenisAktivitasID: testJenisAktivitasID,
		Tanggal:          todayStr(),
		Jumlah:           10,
		Keterangan:       "test aktivitas",
	}, token)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	body := parseBody[model.AktivitasResponse](t, resp)
	assert.Empty(t, body.Errors)
	assert.Equal(t, "submitted", body.Data.Status)
	assert.Equal(t, float64(10), body.Data.Jumlah)
}

func TestCreateAktivitas_ValidationError(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/aktivitas", model.CreateAktivitasRequest{
		KebunID:          "",
		JenisAktivitasID: "",
		Tanggal:          "",
		Jumlah:           -1,
	}, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestCreateAktivitas_Unauthorized(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/aktivitas", model.CreateAktivitasRequest{
		KebunID:          testKebunID,
		JenisAktivitasID: testJenisAktivitasID,
		Tanggal:          todayStr(),
		Jumlah:           5,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestGetAllAktivitas_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/aktivitas?page=1&limit=10", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parsePagedBody[[]model.AktivitasResponse](t, resp)
	assert.GreaterOrEqual(t, body.Paging.Total, int64(0))
}

func TestGetAllAktivitas_FilterByStatus(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/aktivitas?status=submitted&page=1&limit=5", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestGetAktivitasByID_NotFound(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet,
		"/api/v1/aktivitas/00000000-0000-0000-0000-000000000099", nil, token)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestApproveAktivitas_Flow(t *testing.T) {
	pekerjaToken := seedPekerjaToken(t)
	createResp := doRequest(t, http.MethodPost, "/api/v1/aktivitas", model.CreateAktivitasRequest{
		KebunID:          testKebunID,
		JenisAktivitasID: testJenisAktivitasID,
		Tanggal:          todayStr(),
		Jumlah:           15,
		Keterangan:       "approve flow test",
	}, pekerjaToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	created := parseBody[model.AktivitasResponse](t, createResp)
	aktivitasID := created.Data.ID

	adminToken := seedAdminToken(t)
	approveResp := doRequest(t, http.MethodPost,
		"/api/v1/aktivitas/"+aktivitasID+"/approve", nil, adminToken)
	assert.Equal(t, http.StatusOK, approveResp.StatusCode)
	approved := parseBody[model.AktivitasResponse](t, approveResp)
	assert.Equal(t, "approved", approved.Data.Status)
}

func TestRejectAktivitas_Flow(t *testing.T) {
	pekerjaToken := seedPekerjaToken(t)
	createResp := doRequest(t, http.MethodPost, "/api/v1/aktivitas", model.CreateAktivitasRequest{
		KebunID:          testKebunID,
		JenisAktivitasID: testJenisAktivitasID,
		Tanggal:          todayStr(),
		Jumlah:           5,
	}, pekerjaToken)
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	created := parseBody[model.AktivitasResponse](t, createResp)

	adminToken := seedAdminToken(t)
	rejectResp := doRequest(t, http.MethodPost,
		"/api/v1/aktivitas/"+created.Data.ID+"/reject",
		model.AktivitasApprovalRequest{Status: "rejected", RejectionReason: "data tidak lengkap"},
		adminToken)
	assert.Equal(t, http.StatusOK, rejectResp.StatusCode)
	rejected := parseBody[model.AktivitasResponse](t, rejectResp)
	assert.Equal(t, "rejected", rejected.Data.Status)
	assert.Equal(t, "data tidak lengkap", rejected.Data.RejectionReason)
}

func TestBulkSyncAktivitas_Success(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/aktivitas/bulk-sync",
		model.BulkSyncAktivitasRequest{
			Items: []model.CreateAktivitasRequest{
				{KebunID: testKebunID, JenisAktivitasID: testJenisAktivitasID, Tanggal: todayStr(), Jumlah: 3},
				{KebunID: testKebunID, JenisAktivitasID: testJenisAktivitasID, Tanggal: todayStr(), Jumlah: 7},
			},
		}, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
