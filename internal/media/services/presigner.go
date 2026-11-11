package services

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

type R2Presigner struct {
	accountID       string
	accessKeyID     string
	secretAccessKey string
}

func NewR2Presigner(accountID string, accessKeyID string, secretAccessKey string) (*R2Presigner, error) {
	if strings.TrimSpace(accountID) == "" || strings.TrimSpace(accessKeyID) == "" || strings.TrimSpace(secretAccessKey) == "" {
		return nil, fmt.Errorf("Cloudflare account ID and R2 credentials are required")
	}
	return &R2Presigner{
		accountID:       accountID,
		accessKeyID:     accessKeyID,
		secretAccessKey: secretAccessKey,
	}, nil
}

func (p *R2Presigner) PresignPutObject(bucket string, key string, contentType string, now time.Time) string {
	const region = "auto"
	const service = "s3"
	const expires = 900
	dateTime := now.UTC().Format("20060102T150405Z")
	date := now.UTC().Format("20060102")
	host := p.accountID + ".r2.cloudflarestorage.com"
	canonicalURI := "/" + awsURIEncode(bucket) + "/" + awsURIEncodePath(key)
	signedHeaders := "content-type;host"
	scope := date + "/" + region + "/" + service + "/aws4_request"
	query := [][2]string{
		{"X-Amz-Algorithm", "AWS4-HMAC-SHA256"},
		{"X-Amz-Credential", p.accessKeyID + "/" + scope},
		{"X-Amz-Date", dateTime},
		{"X-Amz-Expires", fmt.Sprint(expires)},
		{"X-Amz-SignedHeaders", signedHeaders},
	}
	canonicalQuery := awsCanonicalQuery(query)
	canonicalHeaders := "content-type:" + strings.TrimSpace(contentType) + "\nhost:" + host + "\n"
	canonicalRequest := "PUT\n" + canonicalURI + "\n" + canonicalQuery + "\n" + canonicalHeaders + "\n" + signedHeaders + "\nUNSIGNED-PAYLOAD"
	requestHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := "AWS4-HMAC-SHA256\n" + dateTime + "\n" + scope + "\n" + hex.EncodeToString(requestHash[:])
	signingKey := hmacSHA256([]byte("AWS4"+p.secretAccessKey), date)
	signingKey = hmacSHA256(signingKey, region)
	signingKey = hmacSHA256(signingKey, service)
	signingKey = hmacSHA256(signingKey, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))
	query = append(query, [2]string{"X-Amz-Signature", signature})
	return "https://" + host + canonicalURI + "?" + awsCanonicalQuery(query)
}

func hmacSHA256(key []byte, message string) []byte {
	hash := hmac.New(sha256.New, key)
	_, _ = hash.Write([]byte(message))
	return hash.Sum(nil)
}

func awsURIEncode(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}

func awsURIEncodePath(value string) string {
	segments := strings.Split(value, "/")
	for index := range segments {
		segments[index] = awsURIEncode(segments[index])
	}
	return strings.Join(segments, "/")
}

func awsCanonicalQuery(values [][2]string) string {
	sort.Slice(values, func(i int, j int) bool {
		leftKey, rightKey := awsURIEncode(values[i][0]), awsURIEncode(values[j][0])
		if leftKey == rightKey {
			return awsURIEncode(values[i][1]) < awsURIEncode(values[j][1])
		}
		return leftKey < rightKey
	})
	encoded := make([]string, 0, len(values))
	for _, value := range values {
		encoded = append(encoded, awsURIEncode(value[0])+"="+awsURIEncode(value[1]))
	}
	return strings.Join(encoded, "&")
}
