// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.

// internal/models/server_plan.go
package models

import "encoding/json"

type ServerPlan struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Cost        float64 `json:"cost"`
	FullCost    float64 `json:"full_cost"`
	Period      string  `json:"period"`
	MinMoney    float64 `json:"min_money"`
	CanBonus    bool    `json:"can_bonus"`
	Description string  `json:"description"`
	Active      bool    `json:"active"`
	Enable      bool    `json:"enable"`
	HasParams   bool    `json:"has_params"`
	Selected    bool    `json:"selected"`

	Backup      BackupInfo      `json:"backup"`
	Data        ServerPlanData  `json:"data"`
	ServerGroup int             `json:"server-group"`
	Params      json.RawMessage `json:"params,omitempty"`
}

type BackupInfo struct {
	Cost     float64 `json:"cost"`
	FullCost float64 `json:"full_cost"`
	Period   string  `json:"period"`
	For      string  `json:"for"`
}

type ServerPlanData struct {
	CPU   ResourceInfo `json:"cpu"`
	RAM   MemoryInfo   `json:"ram"`
	Disk  ResourceInfo `json:"disk"`
	Traff ResourceInfo `json:"traff"`
}

type MemoryInfo struct {
	Value float64 `json:"value"`
	Bytes int64   `json:"bytes"`
	For   string  `json:"for"`
}

type ResourceInfo struct {
	Value int    `json:"value"`
	Bytes int64  `json:"bytes,omitempty"`
	For   string `json:"for"`
}

type ServerPlansResponse struct {
	Status    string       `json:"status"`
	StatusMsg string       `json:"status_msg"`
	Data      []ServerPlan `json:"data"`
}
