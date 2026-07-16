package main

import (
	"encoding/json"
	"os"
	"sync"
)

// ComboResult stores the full outcome of a checked combo for replay across sessions
type ComboResult struct {
	Status      string   `json:"s"`             // "invalid", "locked", "ms_only", "hit"
	Username    string   `json:"u,omitempty"`
	UUID        string   `json:"id,omitempty"`
	GamePass    string   `json:"gp,omitempty"`
	RP          string   `json:"rp,omitempty"`
	Balance     string   `json:"bal,omitempty"`
	HypixelInfo string   `json:"hx,omitempty"`
	HypixelClr  string   `json:"hxc,omitempty"`
	DonutInfo   string   `json:"dn,omitempty"`
	DonutClr    string   `json:"dnc,omitempty"`
	NitroCodes  []string `json:"nt,omitempty"` // raw 16-char codes
	IsXGPU      bool     `json:"xgpu,omitempty"`
	IsGP        bool     `json:"isgp,omitempty"`
}

const historyFile = "results/combo_history.json"

var (
	comboHistory = make(map[string]*ComboResult)
	historyMu    sync.RWMutex
)

func loadHistory() {
	data, err := os.ReadFile(historyFile)
	if err != nil {
		return
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	json.Unmarshal(data, &comboHistory) //nolint
}

func saveHistory() {
	historyMu.RLock()
	data, err := json.Marshal(comboHistory)
	historyMu.RUnlock()
	if err != nil {
		return
	}
	os.MkdirAll("results", 0755)
	os.WriteFile(historyFile, data, 0644) //nolint
}

func lookupCombo(combo string) *ComboResult {
	historyMu.RLock()
	defer historyMu.RUnlock()
	return comboHistory[combo]
}

func recordCombo(combo string, result *ComboResult) {
	historyMu.Lock()
	comboHistory[combo] = result
	historyMu.Unlock()
}
