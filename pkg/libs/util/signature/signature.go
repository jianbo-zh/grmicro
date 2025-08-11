package signature

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
)

// SignContent 使用RSA私钥对内容进行签名
func SignContent(privateKey *rsa.PrivateKey, content string) ([]byte, error) {
	// 计算SHA256哈希
	hashed := sha256.Sum256([]byte(content))

	// 使用PKCS#1 v1.5进行签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return nil, fmt.Errorf("rsa.SignPKCS1v15 error: %w", err)
	}

	return signature, nil
}

// VerifySign 使用RSA公钥验证签名
func VerifySign(publicKey *rsa.PublicKey, content string, signature []byte) error {
	// 计算SHA256哈希
	hashed := sha256.Sum256([]byte(content))

	// 验证签名
	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hashed[:], signature)
	if err != nil {
		return fmt.Errorf("rsa.VerifyPKCS1v15 error: %w", err)
	}

	return nil
}

// ParsePKCS1PrivateKey 从PEM格式解析RSA私钥
// 格式：-----BEGIN RSA PRIVATE KEY-----
func ParsePKCS1PrivateKey(pemData []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("pem.Decode block is nil")
	}

	// 解析PKCS#1格式的私钥
	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("x509.ParsePKCS1PrivateKey error: %w", err)
	}

	return priv, nil
}

// ParsePKCS8PrivateKey 从PEM格式解析RSA私钥
// 格式：-----BEGIN PRIVATE KEY-----
func ParsePKCS8PrivateKey(pemData []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("pem.Decode block is nil")
	}

	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("x509.ParsePKCS8PrivateKey error: %w", err)
	}

	rsaPriv, ok := priv.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("rsa.PrivateKey assert failed")
	}

	return rsaPriv, nil
}

// ParsePublicKey 从PEM格式解析RSA公钥
// 格式：-----BEGIN PUBLIC KEY-----
func ParsePublicKey(pemData []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("pem.Decode block is nil")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("x509.ParsePKIXPublicKey error: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("rsa.PublicKey assert failed")
	}

	return rsaPub, nil
}

// ParsePublicKeyFromCert 从证书解析RSA公钥
// 证书格式：-----BEGIN CERTIFICATE-----
func ParsePublicKeyFromCert(certPEM []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(certPEM)
	if block == nil {
		return nil, errors.New("pem.Decode block is nil")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("x509.ParseCertificate error: %w", err)
	}

	rsaPub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("rsa.PublicKey assert failed")
	}

	return rsaPub, nil
}
