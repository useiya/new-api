package model

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

type GeoIPCountryRange struct {
	Id          int64  `json:"id" gorm:"primaryKey"`
	IPVersion   int    `json:"ip_version" gorm:"index:idx_geoip_lookup,priority:1;index"`
	StartKey    string `json:"start_key" gorm:"type:varchar(32);index:idx_geoip_lookup,priority:2;index"`
	EndKey      string `json:"end_key" gorm:"type:varchar(32);index:idx_geoip_lookup,priority:3;index"`
	PrefixLen   int    `json:"prefix_len" gorm:"index"`
	CIDR        string `json:"cidr" gorm:"type:varchar(64);uniqueIndex"`
	CountryCode string `json:"country_code" gorm:"type:varchar(2);index"`
	CreatedAt   int64  `json:"created_at" gorm:"bigint"`
	UpdatedAt   int64  `json:"updated_at" gorm:"bigint"`
}

func (r *GeoIPCountryRange) BeforeCreate(_ *gorm.DB) error {
	now := common.GetTimestamp()
	r.CreatedAt = now
	r.UpdatedAt = now
	return nil
}

func (r *GeoIPCountryRange) BeforeUpdate(_ *gorm.DB) error {
	r.UpdatedAt = common.GetTimestamp()
	return nil
}

func NormalizeGeoIPCountryCode(countryCode string) (string, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if len(countryCode) != 2 {
		return "", fmt.Errorf("invalid country code %q", countryCode)
	}
	for _, r := range countryCode {
		if r < 'A' || r > 'Z' {
			return "", fmt.Errorf("invalid country code %q", countryCode)
		}
	}
	return countryCode, nil
}

func NewGeoIPCountryRange(cidr string, countryCode string) (*GeoIPCountryRange, error) {
	cidr = strings.TrimSpace(cidr)
	if cidr == "" {
		return nil, errors.New("GeoIP CIDR is empty")
	}
	countryCode, err := NormalizeGeoIPCountryCode(countryCode)
	if err != nil {
		return nil, err
	}

	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		ip := net.ParseIP(cidr)
		if ip == nil {
			return nil, err
		}
		if ip.To4() != nil {
			cidr = ip.To4().String() + "/32"
		} else {
			cidr = ip.String() + "/128"
		}
		_, ipNet, err = net.ParseCIDR(cidr)
		if err != nil {
			return nil, err
		}
	}

	version, startKey, endKey, prefixLen, normalizedCIDR, err := geoIPRangeKeys(ipNet)
	if err != nil {
		return nil, err
	}

	return &GeoIPCountryRange{
		IPVersion:   version,
		StartKey:    startKey,
		EndKey:      endKey,
		PrefixLen:   prefixLen,
		CIDR:        normalizedCIDR,
		CountryCode: countryCode,
	}, nil
}

func geoIPRangeKeys(ipNet *net.IPNet) (int, string, string, int, string, error) {
	ones, bits := ipNet.Mask.Size()
	if ones < 0 {
		return 0, "", "", 0, "", errors.New("invalid CIDR mask")
	}

	if bits == 32 {
		start := ipNet.IP.To4()
		if start == nil {
			return 0, "", "", 0, "", errors.New("invalid IPv4 CIDR")
		}
		end := make(net.IP, len(start))
		copy(end, start)
		for i := range end {
			end[i] |= ^ipNet.Mask[i]
		}
		normalized := (&net.IPNet{IP: start, Mask: ipNet.Mask}).String()
		return 4, hex.EncodeToString(start), hex.EncodeToString(end), ones, normalized, nil
	}

	start := ipNet.IP.To16()
	if start == nil {
		return 0, "", "", 0, "", errors.New("invalid IPv6 CIDR")
	}
	mask := ipNet.Mask
	if len(mask) != net.IPv6len {
		return 0, "", "", 0, "", errors.New("invalid IPv6 CIDR mask")
	}
	end := make(net.IP, len(start))
	copy(end, start)
	for i := range end {
		end[i] |= ^mask[i]
	}
	normalized := (&net.IPNet{IP: start, Mask: mask}).String()
	return 6, hex.EncodeToString(start), hex.EncodeToString(end), ones, normalized, nil
}

func GeoIPKeyForIP(ip net.IP) (int, string, error) {
	if ip == nil {
		return 0, "", errors.New("IP is nil")
	}
	if v4 := ip.To4(); v4 != nil {
		return 4, hex.EncodeToString(v4), nil
	}
	if v16 := ip.To16(); v16 != nil {
		return 6, hex.EncodeToString(v16), nil
	}
	return 0, "", fmt.Errorf("invalid IP %q", ip.String())
}

func LookupGeoIPCountry(ip net.IP) (string, error) {
	version, key, err := GeoIPKeyForIP(ip)
	if err != nil {
		return "", err
	}

	var geoRange GeoIPCountryRange
	err = DB.Where("ip_version = ? AND start_key <= ? AND end_key >= ?", version, key, key).
		Order("prefix_len DESC").
		First(&geoRange).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return geoRange.CountryCode, nil
}

func CountGeoIPCountryRanges() (int64, error) {
	var count int64
	err := DB.Model(&GeoIPCountryRange{}).Count(&count).Error
	return count, err
}

func ReplaceGeoIPCountryRanges(ranges []GeoIPCountryRange) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("1 = 1").Delete(&GeoIPCountryRange{}).Error; err != nil {
			return err
		}
		if len(ranges) == 0 {
			return nil
		}
		return tx.CreateInBatches(ranges, 1000).Error
	})
}
