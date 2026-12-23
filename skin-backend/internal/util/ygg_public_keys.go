package util

import (
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"strings"

	"element-skin/backend/internal/model"
)

const MaxYggdrasilPublicKeysPerGroup = 128

func ParseServicesPublicKeys(body []byte) (model.YggdrasilPublicKeys, error) {
	var keys model.YggdrasilPublicKeys
	if err := decodeSinglePublicKeysJSON(body, &keys); err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	return NormalizeYggdrasilPublicKeys(keys)
}

func NormalizeYggdrasilPublicKeys(keys model.YggdrasilPublicKeys) (model.YggdrasilPublicKeys, error) {
	profile, err := normalizeDERYggdrasilPublicKeys("profilePropertyKeys", keys.ProfilePropertyKeys)
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	if len(profile) == 0 {
		return model.YggdrasilPublicKeys{}, errors.New("profilePropertyKeys must contain at least one RSA public key")
	}
	certificates, err := normalizeDERYggdrasilPublicKeys("playerCertificateKeys", keys.PlayerCertificateKeys)
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	return model.YggdrasilPublicKeys{
		PlayerCertificateKeys: certificates,
		ProfilePropertyKeys:   profile,
	}, nil
}

func NormalizePEMYggdrasilPublicKeys(values []string) ([]model.YggdrasilPublicKey, error) {
	if len(values) > MaxYggdrasilPublicKeysPerGroup {
		return nil, fmt.Errorf("signaturePublickeys contains more than %d keys", MaxYggdrasilPublicKeysPerGroup)
	}
	out := make([]model.YggdrasilPublicKey, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		block, rest := pem.Decode([]byte(strings.TrimSpace(value)))
		if block == nil || block.Type != "PUBLIC KEY" || len(strings.TrimSpace(string(rest))) != 0 {
			return nil, errors.New("discovery metadata contains invalid PEM public key")
		}
		if _, err := parseRSAYggdrasilPublicKey(block.Bytes); err != nil {
			return nil, fmt.Errorf("discovery metadata contains invalid RSA public key: %w", err)
		}
		canonical := base64.StdEncoding.EncodeToString(block.Bytes)
		if _, exists := seen[canonical]; exists {
			continue
		}
		seen[canonical] = struct{}{}
		out = append(out, model.YggdrasilPublicKey{PublicKey: canonical})
	}
	return out, nil
}

func MergeYggdrasilPublicKeys(groups ...model.YggdrasilPublicKeys) model.YggdrasilPublicKeys {
	return model.YggdrasilPublicKeys{
		PlayerCertificateKeys: mergeYggdrasilKeyGroups(groups, func(keys model.YggdrasilPublicKeys) []model.YggdrasilPublicKey {
			return keys.PlayerCertificateKeys
		}),
		ProfilePropertyKeys: mergeYggdrasilKeyGroups(groups, func(keys model.YggdrasilPublicKeys) []model.YggdrasilPublicKey {
			return keys.ProfilePropertyKeys
		}),
	}
}

func YggdrasilPublicKeyPEM(encoded string) (string, error) {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return "", err
	}
	if _, err := parseRSAYggdrasilPublicKey(der); err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), nil
}

func normalizeDERYggdrasilPublicKeys(name string, values []model.YggdrasilPublicKey) ([]model.YggdrasilPublicKey, error) {
	if len(values) > MaxYggdrasilPublicKeysPerGroup {
		return nil, fmt.Errorf("%s contains more than %d keys", name, MaxYggdrasilPublicKeysPerGroup)
	}
	out := make([]model.YggdrasilPublicKey, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value.PublicKey))
		if err != nil {
			return nil, fmt.Errorf("%s contains invalid base64 public key: %w", name, err)
		}
		if _, err := parseRSAYggdrasilPublicKey(der); err != nil {
			return nil, fmt.Errorf("%s contains invalid RSA public key: %w", name, err)
		}
		canonical := base64.StdEncoding.EncodeToString(der)
		if _, exists := seen[canonical]; exists {
			continue
		}
		seen[canonical] = struct{}{}
		out = append(out, model.YggdrasilPublicKey{PublicKey: canonical})
	}
	return out, nil
}

func parseRSAYggdrasilPublicKey(der []byte) (*rsa.PublicKey, error) {
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not RSA")
	}
	return key, nil
}

func mergeYggdrasilKeyGroups(groups []model.YggdrasilPublicKeys, selectGroup func(model.YggdrasilPublicKeys) []model.YggdrasilPublicKey) []model.YggdrasilPublicKey {
	out := make([]model.YggdrasilPublicKey, 0)
	seen := map[string]struct{}{}
	for _, group := range groups {
		for _, key := range selectGroup(group) {
			if _, exists := seen[key.PublicKey]; exists {
				continue
			}
			seen[key.PublicKey] = struct{}{}
			out = append(out, key)
		}
	}
	return out
}

func decodeSinglePublicKeysJSON(body []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("response contains multiple JSON values")
		}
		return err
	}
	return nil
}
