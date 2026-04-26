package messaging

func BuildWOAssignedPayload(woKode, woJudul, woID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Work Order Baru",
		Body:          "Kamu ditugaskan ke: " + woJudul + " (" + woKode + ")",
		Type:          "work_order_assigned",
		ReferenceID:   woID,
		ReferenceType: "work_order",
		Data:          map[string]string{"kode": woKode},
	}
}

func BuildWOReminderPayload(woKode, woJudul, woID, deadline string) NotificationPayload {
	return NotificationPayload{
		Title:         "Pengingat Work Order",
		Body:          woJudul + " (" + woKode + ") deadline: " + deadline,
		Type:          "work_order_reminder",
		ReferenceID:   woID,
		ReferenceType: "work_order",
		Data:          map[string]string{"kode": woKode, "deadline": deadline},
	}
}

func BuildWOCompletedPayload(woKode, woJudul, woID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Work Order Selesai",
		Body:          woJudul + " (" + woKode + ") telah ditandai selesai",
		Type:          "work_order_reminder",
		ReferenceID:   woID,
		ReferenceType: "work_order",
	}
}
