package api

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/TwiN/gatus/v5/config/endpoint"
	"github.com/TwiN/gatus/v5/config/suite"
)

const publicHostnameMask = "example.com"

var (
	urlPattern    = regexp.MustCompile(`https?://[^\s"']+`)
	domainPattern = regexp.MustCompile(`\b(?:[a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}\b`)
	ipv4Pattern   = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

func sanitizeEndpointStatus(status *endpoint.Status) *endpoint.Status {
	if status == nil {
		return nil
	}

	sanitized := &endpoint.Status{
		Name:   status.Name,
		Group:  status.Group,
		Key:    status.Key,
		Events: status.Events,
		Uptime: status.Uptime,
	}

	sanitized.Results = make([]*endpoint.Result, len(status.Results))
	for i, result := range status.Results {
		sanitized.Results[i] = sanitizeEndpointResult(result)
	}

	return sanitized
}

func sanitizeEndpointStatuses(statuses []*endpoint.Status) []*endpoint.Status {
	if statuses == nil {
		return nil
	}

	sanitized := make([]*endpoint.Status, len(statuses))
	for i, status := range statuses {
		sanitized[i] = sanitizeEndpointStatus(status)
	}

	return sanitized
}

func sanitizeEndpointResult(result *endpoint.Result) *endpoint.Result {
	if result == nil {
		return nil
	}

	sanitized := *result
	if result.Hostname != "" {
		sanitized.Hostname = publicHostnameMask
	}
	sanitized.Errors = sanitizeErrorMessages(result.Errors)

	return &sanitized
}

func sanitizeSuiteStatus(status *suite.Status) *suite.Status {
	if status == nil {
		return nil
	}

	sanitized := &suite.Status{
		Name:    status.Name,
		Group:   status.Group,
		Key:     status.Key,
		Results: make([]*suite.Result, len(status.Results)),
	}

	for i, result := range status.Results {
		sanitized.Results[i] = sanitizeSuiteResult(result)
	}

	return sanitized
}

func sanitizeSuiteStatuses(statuses []*suite.Status) []*suite.Status {
	if statuses == nil {
		return nil
	}

	sanitized := make([]*suite.Status, len(statuses))
	for i, status := range statuses {
		sanitized[i] = sanitizeSuiteStatus(status)
	}

	return sanitized
}

func sanitizeSuiteResult(result *suite.Result) *suite.Result {
	if result == nil {
		return nil
	}

	sanitized := *result
	sanitized.Errors = sanitizeErrorMessages(result.Errors)
	sanitized.EndpointResults = make([]*endpoint.Result, len(result.EndpointResults))
	for i, endpointResult := range result.EndpointResults {
		sanitized.EndpointResults[i] = sanitizeEndpointResult(endpointResult)
	}

	return &sanitized
}

func sanitizeErrorMessages(errors []string) []string {
	if errors == nil {
		return nil
	}

	sanitized := make([]string, len(errors))
	for i, errMessage := range errors {
		sanitized[i] = sanitizeErrorMessage(errMessage)
	}

	return sanitized
}

func sanitizeErrorMessage(errMessage string) string {
	if errMessage == "" {
		return errMessage
	}

	errMessage = urlPattern.ReplaceAllStringFunc(errMessage, func(rawURL string) string {
		parsed, err := url.Parse(rawURL)
		if err != nil {
			return rawURL
		}
		parsed.Host = publicHostnameMask
		return parsed.String()
	})
	errMessage = domainPattern.ReplaceAllString(errMessage, publicHostnameMask)
	errMessage = ipv4Pattern.ReplaceAllString(errMessage, publicHostnameMask)

	return strings.ReplaceAll(errMessage, "<redacted>", publicHostnameMask)
}
