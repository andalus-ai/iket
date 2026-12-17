package main

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

func buildGeneratedDockerConfigYAML(answers dockerWizardAnswers) (string, error) {
	configText := fmt.Sprintf(prebuiltConfigTemplate, answers.AdminPassword)
	var cfg map[string]interface{}
	if err := yaml.Unmarshal([]byte(configText), &cfg); err != nil {
		return "", err
	}

	security := ensureMap(cfg, "security")
	tls := ensureMap(security, "tls")
	tls["serverNames"] = answers.ServerNames
	tls["serverIPs"] = answers.ServerIPs

	if answers.EnableBasicAuth {
		security["enableBasicAuth"] = true
		security["basicAuthUsers"] = map[string]interface{}{"admin": answers.AdminPassword}
	} else {
		security["enableBasicAuth"] = false
		security["basicAuthUsers"] = map[string]interface{}{}
	}

	plugins := ensureMap(cfg, "plugins")
	for key := range plugins {
		delete(plugins, key)
	}

	if answers.AuthMode == "apikey" {
		plugins["apikey"] = map[string]interface{}{
			"enabled":     true,
			"header_name": answers.APIKeyHeaderName,
			"query_param": "api_key",
			"clients": []map[string]interface{}{{
				"id":     answers.APIKeyClientID,
				"name":   answers.APIKeyClientName,
				"key":    answers.APIKeyClientKey,
				"group":  answers.APIKeyClientGroup,
				"scopes": answers.APIKeyScopes,
			}},
		}
	} else if answers.AuthMode == "jwt" {
		algorithms := []string{answers.JWTAlgorithm}
		plugins["jwt"] = map[string]interface{}{
			"enabled":    true,
			"algorithms": algorithms,
		}
		if strings.EqualFold(strings.TrimSpace(answers.JWTAlgorithm), "HS256") {
			plugins["jwt"].(map[string]interface{})["secret"] = answers.JWTSecret
		} else {
			plugins["jwt"].(map[string]interface{})["public_key_file"] = answers.JWTPublicKeyFile
		}
		security["jwt"] = map[string]interface{}{
			"enabled":    true,
			"algorithms": algorithms,
			"required":   false,
		}
		if strings.EqualFold(strings.TrimSpace(answers.JWTAlgorithm), "HS256") {
			security["jwt"].(map[string]interface{})["secret"] = answers.JWTSecret
		} else {
			security["jwt"].(map[string]interface{})["publicKeyFile"] = answers.JWTPublicKeyFile
		}
	} else if answers.AuthMode == "oauth2" {
		plugins["oauth2"] = map[string]interface{}{
			"enabled":        true,
			"introspect_url": answers.OAuth2IntrospectURL,
			"client_id":      answers.OAuth2ClientID,
			"client_secret":  answers.OAuth2ClientSecret,
		}
	}

	applyGovernancePreset(ensureMap(security, "mutationPolicy"), answers.GovernancePreset)

	bytes, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func ensureMap(root map[string]interface{}, key string) map[string]interface{} {
	if value, ok := root[key].(map[string]interface{}); ok {
		return value
	}
	next := map[string]interface{}{}
	root[key] = next
	return next
}
