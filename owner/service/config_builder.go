package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"reflect"

	"github.com/hyperledger-labs/fabric-smart-client/node"
	"github.com/hyperledger-labs/fabric-token-sdk/token"
	v1 "github.com/hyperledger-labs/fabric-token-sdk/token/core/zkatdlog/nogh/v1/setup"
	"github.com/hyperledger-labs/fabric-token-sdk/token/services/identity/idemix/crypto"
	"github.com/hyperledger-labs/fabric-token-sdk/token/services/identity/idemix/crypto/protos-go/config"
)

type AutoConfigBuilder struct {
	node *node.Node
}

func NewAutoConfigBuilder(node *node.Node) *AutoConfigBuilder {
	return &AutoConfigBuilder{
		node: node,
	}
}

type SignerConfigJSON struct {
	Cred                            string `json:"Cred"`                              // 凭证（base64字符串）
	Sk                              string `json:"Sk"`                                // 私钥（base64字符串）
	EnrollmentID                    string `json:"enrollment_id"`                     // 注册ID
	CredentialRevocationInformation string `json:"credential_revocation_information"` // 撤销信息（base64字符串）
	CurveID                         string `json:"curveID"`                           // 曲线ID
	RevocationHandle                string `json:"revocation_handle"`                 // 撤销句柄
}

// func parseSignerConfigJSON(jsonStr string) (*SignerConfigJSON, error) {
// 	var config SignerConfigJSON
// 	err := json.Unmarshal([]byte(jsonStr), &config)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to parse JSON: %w", err)
// 	}
// 	return &config, nil
// }

// BuildIdemixConfig 从SignerConfig自动构建完整的IdemixConfig
func (b *AutoConfigBuilder) BuildIdemixConfig(ctx context.Context, signerConfig SignerConfigJSON) (*config.IdemixConfig, error) {
	issuerKey, err := b.getIssuerPublicKey(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get issuer public key: %w", err)
	}

	cred, _ := base64.StdEncoding.DecodeString(signerConfig.Cred)
	sk, _ := base64.StdEncoding.DecodeString(signerConfig.Sk)
	cri, _ := base64.StdEncoding.DecodeString(signerConfig.CredentialRevocationInformation)

	var pbSignerConfig *config.IdemixSignerConfig = &config.IdemixSignerConfig{
		Sk:                              sk,
		Cred:                            cred,
		CredentialRevocationInformation: cri,
		EnrollmentId:                    signerConfig.EnrollmentID,
		RevocationHandle:                signerConfig.RevocationHandle,
	}

	// 3. 构建完整的IdemixConfig
	idemixConfig := &config.IdemixConfig{
		Version: crypto.ProtobufProtocolVersionV1,
		Ipk:     issuerKey,
		Signer:  pbSignerConfig,
	}

	return idemixConfig, nil
}

func (b *AutoConfigBuilder) getIssuerPublicKey(ctx context.Context) ([]byte, error) {

	key, err := b.getIssuerKeyFromTMS(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get issuer key from TMS: %w", err)
	}
	return key, nil
}

func (b *AutoConfigBuilder) getIssuerKeyFromTMS(ctx context.Context) ([]byte, error) {
	// 复用现有的getIssuerPublicKey逻辑
	// 这里需要创建一个临时的方法来获取issuer key
	// 实际上应该从FabricSmartClient中提取这个逻辑

	// 获取TMS
	tms := token.GetManagementService(b.node)
	if tms == nil {
		return nil, errors.New("failed to get token management service")
	}

	// 获取PublicParametersManager
	ppm := tms.PublicParametersManager()
	if ppm == nil {
		return nil, errors.New("failed to get public parameters manager")
	}

	// 获取PublicParameters
	pp := ppm.PublicParameters()
	if pp == nil {
		return nil, errors.New("public parameters not available")
	}

	// 直接类型断言到v1.PublicParams
	if ppImpl, ok := pp.PublicParameters.(*v1.PublicParams); ok {
		if len(ppImpl.IdemixIssuerPublicKeys) == 0 {
			return nil, errors.New("no Idemix issuer public keys found")
		}
		return ppImpl.IdemixIssuerPublicKeys[0].PublicKey, nil
	}

	return nil, errors.New("Idemix issuer public keys not supported by current token driver")
}

func (f *AutoConfigBuilder) getAllIssuerPublicKeys(ctx context.Context) ([][]byte, error) {
	// 获取TMS
	tms := token.GetManagementService(f.node)
	if tms == nil {
		return nil, errors.New("failed to get token management service")
	}

	// 获取PublicParametersManager
	ppm := tms.PublicParametersManager()
	if ppm == nil {
		return nil, errors.New("failed to get public parameters manager")
	}

	// 获取PublicParameters
	pp := ppm.PublicParameters()
	if pp == nil {
		return nil, errors.New("public parameters not available")
	}

	// 使用反射来调用IdemixIssuerPublicKeys方法
	val := reflect.ValueOf(pp.PublicParameters)
	method := val.MethodByName("IdemixIssuerPublicKeys")
	if method.IsValid() {
		results := method.Call(nil)
		if len(results) > 0 {
			keys := results[0]
			if keys.Kind() == reflect.Slice && keys.Len() > 0 {
				var publicKeys [][]byte
				for i := 0; i < keys.Len(); i++ {
					key := keys.Index(i)
					if key.Kind() == reflect.Struct {
						publicKeyField := key.FieldByName("PublicKey")
						if publicKeyField.IsValid() && publicKeyField.Kind() == reflect.Slice {
							publicKeys = append(publicKeys, publicKeyField.Bytes())
						}
					}
				}
				if len(publicKeys) > 0 {
					return publicKeys, nil
				}
			}
		}
	}

	// 如果反射调用失败，尝试直接类型断言到v1.PublicParams
	if ppImpl, ok := pp.PublicParameters.(*v1.PublicParams); ok {
		if len(ppImpl.IdemixIssuerPublicKeys) == 0 {
			return nil, errors.New("no Idemix issuer public keys found")
		}
		var publicKeys [][]byte
		for _, key := range ppImpl.IdemixIssuerPublicKeys {
			publicKeys = append(publicKeys, key.PublicKey)
		}
		return publicKeys, nil
	}

	// 如果都不支持，返回错误
	return nil, errors.New("Idemix issuer public keys not supported by current token driver")
}
