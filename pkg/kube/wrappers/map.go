package wrappers

import (
	"net/url"
	"strings"
)

func makeMap(value string) map[string]string {
	propertiesMap := make(map[string]string)

	propertyParams := strings.Split(value, ",")
	for _, propertyParam := range propertyParams {
		splitted := strings.SplitN(propertyParam, ":", 2)
		if len(splitted) != 2 {
			if propertyParam != "" {
				logger.Warnf("Ignoring property %q: expected key:value", propertyParam)
			}
			continue
		}
		propertiesMap[splitted[0]] = splitted[1]
	}

	return propertiesMap
}

func getAnnotationValue(annotations map[string]string, key string) string {
	if annotations != nil {
		if value, ok := annotations[key]; ok {
			return value
		}
	}
	return ""
}

func getAndValidateURLAnnotation(annotations map[string]string, key string) string {
	urlValue := getAnnotationValue(annotations, key)
	if urlValue == "" {
		return ""
	}

	parsedURL, err := url.Parse(urlValue)
	if err != nil {
		logger.Warn(err)
		return ""
	}
	if parsedURL.Scheme == "" {
		logger.Warnf("URL %q is missing a scheme", urlValue)
		return ""
	}

	return parsedURL.String()
}
