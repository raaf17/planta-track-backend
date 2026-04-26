package messaging

import "fmt"

func BuildPenggajianApprovedPayload(bulan, tahun int, penggajianID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Gaji Disetujui",
		Body:          fmt.Sprintf("Penggajian periode %02d/%d kamu telah disetujui", bulan, tahun),
		Type:          "penggajian_approved",
		ReferenceID:   penggajianID,
		ReferenceType: "penggajian",
	}
}

func BuildPenggajianPaidPayload(bulan, tahun int, gajiBersih float64, penggajianID string) NotificationPayload {
	return NotificationPayload{
		Title:         "Gaji Telah Dibayar",
		Body:          fmt.Sprintf("Gaji periode %02d/%d sebesar Rp %.0f telah dibayarkan", bulan, tahun, gajiBersih),
		Type:          "penggajian_paid",
		ReferenceID:   penggajianID,
		ReferenceType: "penggajian",
		Data:          map[string]string{"gaji_bersih": fmt.Sprintf("%.0f", gajiBersih)},
	}
}
