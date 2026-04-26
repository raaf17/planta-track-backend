package messaging

func BuildAbsensiCheckInPayload(userName, kebunName, absensiID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Absensi Check-In",
		Body:          userName + " telah check-in di " + kebunName,
		Type:          "absensi_checkin",
		ReferenceID:   absensiID,
		ReferenceType: "absensi",
	}
}

func BuildAbsensiCheckOutPayload(userName, kebunName, absensiID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Absensi Check-Out",
		Body:          userName + " telah check-out dari " + kebunName,
		Type:          "absensi_checkout",
		ReferenceID:   absensiID,
		ReferenceType: "absensi",
	}
}

func BuildAbsensiApprovalPayload(status, absensiID string) NotificationPayload {
	body := "Absensi kamu telah disetujui"
	if status == "rejected" {
		body = "Absensi kamu telah ditolak"
	}
	return NotificationPayload{
		Title:         "Status Absensi",
		Body:          body,
		Type:          "absensi_approval",
		ReferenceID:   absensiID,
		ReferenceType: "absensi",
		Data:          map[string]string{"status": status},
	}
}
