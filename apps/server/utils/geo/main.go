package geo

import (
	"net"
	"sync"

	"github.com/oschwald/geoip2-golang"
)

// GeoInfo contains geolocation data for an IP address
type GeoInfo struct {
	Country     string  `json:"country"`      // ISO country code (e.g., "US", "IN")
	CountryName string  `json:"country_name"` // Full country name
	City        string  `json:"city"`
	Region      string  `json:"region"`      // State/province
	RegionCode  string  `json:"region_code"` // State/province code
	PostalCode  string  `json:"postal_code"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone"`
}

var (
	db     *geoip2.Reader
	dbOnce sync.Once
	dbErr  error
)

// Init initializes the GeoIP database
// Call this once at startup with the path to your GeoLite2-City.mmdb file
func Init(dbPath string) error {
	dbOnce.Do(func() {
		db, dbErr = geoip2.Open(dbPath)
	})
	return dbErr
}

// Close closes the GeoIP database
func Close() {
	if db != nil {
		db.Close()
	}
}

// Lookup performs a geolocation lookup for the given IP address
func Lookup(ipStr string) *GeoInfo {
	if db == nil {
		return nil
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return nil
	}

	record, err := db.City(ip)
	if err != nil {
		return nil
	}

	info := &GeoInfo{
		Latitude:  record.Location.Latitude,
		Longitude: record.Location.Longitude,
		Timezone:  record.Location.TimeZone,
	}

	// Country
	if record.Country.IsoCode != "" {
		info.Country = record.Country.IsoCode
		if name, ok := record.Country.Names["en"]; ok {
			info.CountryName = name
		}
	}

	// City
	if name, ok := record.City.Names["en"]; ok {
		info.City = name
	}

	// Region (subdivision)
	if len(record.Subdivisions) > 0 {
		sub := record.Subdivisions[0]
		info.RegionCode = sub.IsoCode
		if name, ok := sub.Names["en"]; ok {
			info.Region = name
		}
	}

	// Postal code
	info.PostalCode = record.Postal.Code

	return info
}

// IsInitialized returns true if the GeoIP database is loaded
func IsInitialized() bool {
	return db != nil
}
