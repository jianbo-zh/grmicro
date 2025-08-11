package service

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tjfoc/gmsm/sm2"
	"github.com/tjfoc/gmsm/sm3"
	"github.com/tjfoc/gmsm/sm4"

	"github.com/go-kratos/kratos/v2/log"
)

const (
	CarDataPath   = "/app/business/gpsRealTime/Message"
	AlarmDataPath = "/app/business/fault/Message"
	OrderDataPath = "/app/api/external/order"
)

// 通用请求结构
type ThirdPartyRequest struct {
	AppId         string `json:"app_id"`
	EncryptedData string `json:"encrypted_data"`
	Timestamp     string `json:"timestamp"`
	Sign          string `json:"sign,omitempty"`
}

// 通用响应结构
type ThirdPartyResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type CarTestService struct {
	logger *log.Helper

	lib *EncDecLib
}

func NewCarTestService(logger log.Logger) *CarTestService {
	return &CarTestService{
		logger: log.NewHelper(logger),
		lib: &EncDecLib{
			Sm4Key:        "bb0873ce314c42f7bb0873ce314c42f7",                                                                                                 // 替换为实际的SM4密钥
			Sm2PrivateKey: "b6ae49ba6a2f6356d85be3f8a880453aeca954c979dd49dc65ddf68bc65e8d86",                                                                 // 替换为实际的SM2私钥
			Sm2PublicKey:  "564e91f05a56b9be1acd68837112c173e6a765f24cb7d01731598da0900c1e71ad5fa9220b1e30945cf7e9764c602f7170c05a1c8ccef1b68f7fb98a6422d7d4", // 替换为实际的SM2公钥
		},
	}
}

func (f *CarTestService) RegisterFileRoute(srv *http.Server) {
	route := srv.Route("/")

	route.POST(CarDataPath, f.CarDataHandler)
	route.POST(AlarmDataPath, f.AlarmDataHandler)
	route.PUT(OrderDataPath, f.OrderDataHandler)
}

func (f *CarTestService) CarDataHandler(ctx http.Context) error {
	return f.logHandler(ctx, "cardata")
}

func (f *CarTestService) AlarmDataHandler(ctx http.Context) error {
	return f.logHandler(ctx, "alarmdata")
}

func (f *CarTestService) OrderDataHandler(ctx http.Context) error {
	return f.logHandler(ctx, "orderdata")
}

func (f *CarTestService) logHandler(ctx http.Context, group string) error {
	fmt.Printf("\n\n======== handle group: %s %s ========", group, time.Now().Format(time.DateTime))
	body, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return fmt.Errorf("io.ReadAll error: %w", err)
	}

	fmt.Printf("\nReceived body: %s", string(body))

	var req ThirdPartyRequest
	if err = json.Unmarshal(body, &req); err != nil {
		return fmt.Errorf("json.Unmarshal body error: %w", err)
	}

	// 解密数据
	decryptedData, err := f.lib.DecryptData(req.EncryptedData)
	if err != nil {
		return fmt.Errorf("decryptData error: %w", err)
	}
	fmt.Printf("\nDecrypted Data: %s", decryptedData)

	// 验证签名
	isValid, err := f.lib.VerifySign(f.lib.GenerateSignString(req), req.Sign)
	if err != nil {
		return fmt.Errorf("verifySign error: %w", err)
	}
	fmt.Printf("\nSignature valid: %v", isValid)

	res := ThirdPartyResponse{
		Code:    "200",
		Message: "Success",
	}

	w := ctx.Response()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		return fmt.Errorf("json.Encode response error: %w", err)
	}

	return nil
}

type EncDecLib struct {
	Sm4Key        string
	Sm2PrivateKey string
	Sm2PublicKey  string
}

// SM4加密实现（ECB模式）
func (c *EncDecLib) EncryptData(data []byte) (string, error) {
	if c.Sm4Key == "" {
		return "", fmt.Errorf("SM4 key is empty")
	}

	// 将16进制密钥转换为字节数组
	var keyBytes []byte
	var err error

	if len(c.Sm4Key) == 32 { // 16字节的16进制表示
		keyBytes, err = hex.DecodeString(c.Sm4Key)
		if err != nil {
			return "", fmt.Errorf("invalid SM4 key format: %v", err)
		}
	} else if len(c.Sm4Key) == 16 { // 如果是16字节的ASCII字符串
		keyBytes = []byte(c.Sm4Key)
	} else {
		// 如果密钥长度不是16字节，需要处理
		keyStr := c.Sm4Key
		if len(keyStr) < 16 {
			// 重复密钥直到达到16字节
			for len(keyStr) < 16 {
				keyStr += c.Sm4Key
			}
		}
		keyBytes = []byte(keyStr[:16])
	}

	// 创建SM4实例并加密
	cipher, err := sm4.NewCipher(keyBytes)
	if err != nil {
		return "", fmt.Errorf("create SM4 cipher failed: %v", err)
	}

	// 填充数据到16字节的倍数（PKCS7Padding）
	paddedData := pkcs7Padding(data, sm4.BlockSize)

	// ECB模式加密
	encrypted := make([]byte, len(paddedData))
	for i := 0; i < len(paddedData); i += sm4.BlockSize {
		cipher.Encrypt(encrypted[i:i+sm4.BlockSize], paddedData[i:i+sm4.BlockSize])
	}

	// 返回base64编码的加密结果
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// PKCS7填充
func pkcs7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

// PKCS7去填充
func pkcs7UnPadding(data []byte) []byte {
	length := len(data)
	unpadding := int(data[length-1])
	return data[:(length - unpadding)]
}

// SM4解密实现（ECB模式）
func (c *EncDecLib) DecryptData(encryptedData string) ([]byte, error) {
	if c.Sm4Key == "" {
		return nil, fmt.Errorf("SM4 key is empty")
	}

	// base64解码
	cipherText, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, fmt.Errorf("base64 decode failed: %v", err)
	}

	// 将16进制密钥转换为字节数组
	var keyBytes []byte
	if len(c.Sm4Key) == 32 {
		keyBytes, err = hex.DecodeString(c.Sm4Key)
		if err != nil {
			return nil, fmt.Errorf("invalid SM4 key format: %v", err)
		}
	} else {
		keyBytes = []byte(c.Sm4Key)
		if len(keyBytes) < 16 {
			padding := make([]byte, 16-len(keyBytes))
			keyBytes = append(keyBytes, padding...)
		} else if len(keyBytes) > 16 {
			keyBytes = keyBytes[:16]
		}
	}

	// 创建SM4实例并解密
	cipher, err := sm4.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("create SM4 cipher failed: %v", err)
	}

	// ECB模式解密
	decrypted := make([]byte, len(cipherText))
	for i := 0; i < len(cipherText); i += sm4.BlockSize {
		cipher.Decrypt(decrypted[i:i+sm4.BlockSize], cipherText[i:i+sm4.BlockSize])
	}

	// 去除填充
	return pkcs7UnPadding(decrypted), nil
}

// 生成签名字符串（按字段字母序排列）
func (c *EncDecLib) GenerateSignString(request ThirdPartyRequest) string {
	// 将请求参数按字母序排列
	params := make(map[string]string)
	params["app_id"] = request.AppId
	params["encrypted_data"] = request.EncryptedData
	params["timestamp"] = request.Timestamp

	// 按key排序
	var keys []string
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 构建签名字符串
	var signParts []string
	for _, k := range keys {
		if params[k] != "" {
			signParts = append(signParts, fmt.Sprintf("%s=%s", k, params[k]))
		}
	}

	return strings.Join(signParts, "&")
}

// SM2验签实现
// 验签算法：验证sm2(sm3(json_str))的签名
func (c *EncDecLib) VerifySign(data string, signature string) (bool, error) {
	if c.Sm2PublicKey == "" {
		return false, fmt.Errorf("SM2公钥未配置，跳过验签") // 没有公钥时认为验签通过
	}

	if signature == "" {
		return true, nil
	}

	// 1. 先用SM3对数据进行哈希
	sm3Hash := sm3.Sm3Sum([]byte(data))

	// 2. 解析公钥（16进制字符串转换为字节数组）
	publicKeyBytes, err := hex.DecodeString(c.Sm2PublicKey)
	if err != nil {
		return false, fmt.Errorf("invalid SM2 public key format: %v", err)
	}

	// 3. 确保公钥是64字节（32字节X坐标 + 32字节Y坐标）
	if len(publicKeyBytes) != 64 {
		return false, fmt.Errorf("invalid SM2 public key length: expected 64 bytes, got %d", len(publicKeyBytes))
	}

	// 4. 解析签名
	signatureBytes, err := hex.DecodeString(signature)
	if err != nil {
		return false, fmt.Errorf("invalid signature format: %v", err)
	}

	// 5. 确保签名是64字节（32字节r + 32字节s）
	if len(signatureBytes) != 64 {
		return false, fmt.Errorf("invalid signature length: expected 64 bytes, got %d", len(signatureBytes))
	}

	// 6. 提取r和s
	rBytes := signatureBytes[:32]
	sBytes := signatureBytes[32:]
	r := new(big.Int).SetBytes(rBytes)
	s := new(big.Int).SetBytes(sBytes)

	// 7. 构建SM2公钥对象
	publicKey := &sm2.PublicKey{
		Curve: sm2.P256Sm2(),
		X:     new(big.Int).SetBytes(publicKeyBytes[:32]),
		Y:     new(big.Int).SetBytes(publicKeyBytes[32:]),
	}

	// 8. 验证签名
	isValid := sm2.Verify(publicKey, sm3Hash[:], r, s)

	return isValid, nil
}
