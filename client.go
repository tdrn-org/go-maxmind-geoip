//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package maxmindgeoip

import (
	"context"
	"net/http"
	"net/url"

	"github.com/tdrn-org/go-maxmind-geoip/api"
)

const (
	// CodeIPAddressInvalid - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeIPAddressInvalid string = "IP_ADDRESS_INVALID"

	// CodeIPAddressRequired - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeIPAddressRequired string = "IP_ADDRESS_REQUIRED"

	// CodeIPAddressReserved - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeIPAddressReserved string = "IP_ADDRESS_RESERVED"

	// CodeServiceInvalid - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeServiceInvalid string = "SERVICE_INVALID"

	// CodeAuthorizationInvalid - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeAuthorizationInvalid string = "AUTHORIZATION_INVALID"

	// CodeLicenseKeyRequired - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeLicenseKeyRequired string = "LICENSE_KEY_REQUIRED"

	// CodeAccountIDRequired - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeAccountIDRequired string = "ACCOUNT_ID_REQUIRED"

	// CodeInsufficientFunds - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeInsufficientFunds string = "INSUFFICIENT_FUNDS"

	// CodePermissionRequired - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodePermissionRequired string = "PERMISSION_REQUIRED"

	// CodeIPAddressNotFound - See https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	CodeIPAddressNotFound string = "IP_ADDRESS_NOT_FOUND"
)

// APIError wraps API specific error codes.
type APIError struct {
	// Status contains the HTTP status code.
	Status int
	// Code contains the API response code as listed under https://dev.maxmind.com/geoip/docs/web-services/responses/#errors
	// or the HTTP status code text for API errors without a defined code.
	Code string
}

func newAPIError(status int, code string) error {
	return &APIError{Status: status, Code: code}
}

func (e *APIError) Error() string {
	return e.Code
}

const endpointPath string = "/geoip/v2.1/"

// GeoIPEndpointURL is the Endpoint URL for the GeoIP web service.
var GeoIPEndpointURL *url.URL = func() *url.URL {
	url, err := url.Parse("https://geoip.maxmind.com")
	if err != nil {
		panic(err)
	}
	return url.JoinPath(endpointPath)
}()

// GeoLiteEndpointURL is the Endpoint URL for the GeoLite web service.
var GeoLiteEndpointURL *url.URL = func() *url.URL {
	url, err := url.Parse("https://geolite.info")
	if err != nil {
		panic(err)
	}
	return url.JoinPath(endpointPath)
}()

// NewClient creates a new Client instance using the given
// endpoint URL as well as Client options.
func NewClient(apiURL *url.URL, username, password string, options ...ClientOption) (*Client, error) {
	prepareReq := func(ctx context.Context, req *http.Request) error {
		req.SetBasicAuth(username, password)
		req.Header.Set("Accept", "application/json")
		return nil
	}
	return newClient(apiURL, append(options, WithRequestEditors(prepareReq), WithCheckAPIResponseHandler(checkAPIResponseHandler))...)
}

func checkAPIResponseHandler(httpResponse *http.Response, response any) (bool, error) {
	if 200 <= httpResponse.StatusCode && httpResponse.StatusCode < 300 {
		return false, nil
	}
	switch response := response.(type) {
	case *api.GetCityResponse:
		if response.ApplicationvndMaxmindComErrorJSON400 != nil {
			return false, newAPIError(httpResponse.StatusCode, response.ApplicationvndMaxmindComErrorJSON400.Code)
		}
	case *api.GetCountryResponse:
		if response.ApplicationvndMaxmindComErrorJSON400 != nil {
			return false, newAPIError(httpResponse.StatusCode, response.ApplicationvndMaxmindComErrorJSON400.Code)
		}
	default:
		if httpResponse.StatusCode == http.StatusTooManyRequests {
			return false, newAPIError(httpResponse.StatusCode, http.StatusText(httpResponse.StatusCode))
		}
	}
	return false, APIFailure(4, httpResponse.Status)
}
