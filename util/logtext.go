// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package util

import (
	"fmt"
	"strings"

	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
)

// PlmnText writes a PLMN as "001-01" (MCC-MNC) for log lines.
func PlmnText(p models.PlmnId) string {
	return p.Mcc + "-" + p.Mnc
}

// SnssaiText writes a slice as "1-010203" (SST-SD), or "1" when it has no SD.
func SnssaiText(s models.Snssai) string {
	if s.Sd == nil || *s.Sd == "" {
		return fmt.Sprint(s.Sst)
	}
	return fmt.Sprintf("%d-%s", s.Sst, strings.ToLower(*s.Sd))
}

// TaiText writes a tracking area as "001-01-000001" (MCC-MNC-TAC).
func TaiText(t models.Tai) string {
	return PlmnText(t.PlmnId) + "-" + t.Tac
}
