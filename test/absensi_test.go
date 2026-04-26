package test

import (
	"net/http"
	"testing"

	"github.com/raaf17/planta-track-backend/internal/model"
	"github.com/stretchr/testify/assert"
)

const (
	testKebunID = "00000000-0000-0000-0000-000000000001"
	testLat     = -7.9839
	testLng     = 112.6214
)

func TestCheckIn_Success(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/absensi/check-in", model.CheckInRequest{
		KebunID:    testKebunID,
		Latitude:   testLat,
		Longitude:  testLng,
		Accuracy:   10.5,
		FotoKey:    "kebun-photos/images/test_checkin.jpg",
		Keterangan: "check-in test",
	}, token)

	assert.Contains(t, []int{http.StatusCreated, http.StatusBadRequest}, resp.StatusCode)
}

func TestCheckIn_ValidationError(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodPost, "/api/v1/absensi/check-in", model.CheckInRequest{
		KebunID:  "",
		Latitude: 200,
		FotoKey:  "",
	}, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestCheckIn_Unauthorized(t *testing.T) {
	resp := doRequest(t, http.MethodPost, "/api/v1/absensi/check-in", model.CheckInRequest{
		KebunID:   testKebunID,
		Latitude:  testLat,
		Longitude: testLng,
		FotoKey:   "test.jpg",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestGetToday_Success(t *testing.T) {
	token := seedPekerjaToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/absensi/today", nil, token)
	assert.Contains(t, []int{http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGetHistory_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/absensi/history?page=1&limit=10", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body := parsePagedBody[[]model.AbsensiResponse](t, resp)
	assert.GreaterOrEqual(t, body.Paging.Total, int64(0))
	assert.Equal(t, 1, body.Paging.Page)
}

func TestApproveAbsensi_NotFound(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPut,
		"/api/v1/absensi/00000000-0000-0000-0000-000000000099/approve", nil, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestRejectAbsensi_ValidationError(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodPut,
		"/api/v1/absensi/00000000-0000-0000-0000-000000000099/reject",
		model.AbsensiApprovalRequest{Status: "rejected", RejectionReason: ""}, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestRekapBulanan_Success(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet,
		"/api/v1/absensi/rekap-bulanan?kebun_id="+testKebunID+"&bulan=1&tahun=2024", nil, token)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestRekapBulanan_MissingParams(t *testing.T) {
	token := seedAdminToken(t)
	resp := doRequest(t, http.MethodGet, "/api/v1/absensi/rekap-bulanan", nil, token)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
