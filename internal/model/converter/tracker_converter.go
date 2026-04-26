package converter

import (
	"github.com/raaf17/planta-track-backend/internal/entity"
	"github.com/raaf17/planta-track-backend/internal/model"
)

func GPSToLiveResponse(g *entity.GPSTracking, avatarURL string) *model.LiveTrackerResponse {
	if g == nil {
		return nil
	}
	resp := &model.LiveTrackerResponse{
		UserID:    g.UserID,
		AvatarURL: avatarURL,
		Latitude:  g.Latitude,
		Longitude: g.Longitude,
		Accuracy:  g.Accuracy,
		Battery:   g.Battery,
		IsInArea:  g.IsInArea,
		KebunID:   g.KebunID,
		UpdatedAt: g.Timestamp,
	}
	if g.User != nil {
		resp.UserName = g.User.Name
	}
	return resp
}
