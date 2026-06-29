package common

import (
	"fmt"
	"math"
	"strings"
	"sync"
)

var topupGroupRatio = map[string]float64{
	"default": 1,
	"vip":     1,
	"svip":    1,
}
var topupGroupRatioMutex sync.RWMutex

func TopupGroupRatio2JSONString() string {
	topupGroupRatioMutex.RLock()
	defer topupGroupRatioMutex.RUnlock()
	jsonBytes, err := Marshal(topupGroupRatio)
	if err != nil {
		SysError("error marshalling topup group ratio: " + err.Error())
	}
	return string(jsonBytes)
}

func ValidateTopupGroupRatioJSONString(jsonStr string) error {
	_, err := parseTopupGroupRatioJSONString(jsonStr)
	return err
}

func parseTopupGroupRatioJSONString(jsonStr string) (map[string]float64, error) {
	parsed := make(map[string]float64)
	if err := UnmarshalJsonStr(jsonStr, &parsed); err != nil {
		return nil, err
	}
	if len(parsed) == 0 {
		return nil, fmt.Errorf("topup group ratio cannot be empty")
	}
	for group, ratio := range parsed {
		if strings.TrimSpace(group) == "" {
			return nil, fmt.Errorf("topup group ratio contains empty group name")
		}
		if ratio <= 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
			return nil, fmt.Errorf("topup group ratio for %q must be a positive finite number", group)
		}
	}
	return parsed, nil
}

func UpdateTopupGroupRatioByJSONString(jsonStr string) error {
	parsed, err := parseTopupGroupRatioJSONString(jsonStr)
	if err != nil {
		return err
	}
	topupGroupRatioMutex.Lock()
	defer topupGroupRatioMutex.Unlock()
	topupGroupRatio = parsed
	return nil
}

func GetTopupGroupRatio(name string) float64 {
	topupGroupRatioMutex.RLock()
	defer topupGroupRatioMutex.RUnlock()
	ratio, ok := topupGroupRatio[name]
	if !ok {
		SysError("topup group ratio not found: " + name)
		return 1
	}
	return ratio
}
