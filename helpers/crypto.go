package helpers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"github.com/zenazn/pkcs7pad"
)

func ToMD5(s string) string {
	m := md5.New()
	m.Write([]byte(s))
	r := m.Sum(nil)

	return string(r)
}

func unlockDecrypt(s string, sec string) (string, error) {
	dec, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	decSec, err := base64.StdEncoding.DecodeString(sec)
	if err != nil {
		return "", err
	}

	a, err := aes.NewCipher(decSec)
	if err != nil {
		return "", err
	}

	if len(string(dec)) == 0 || len(string(dec))%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}

	c := cipher.NewCBCDecrypter(a, []byte("0102030405060708"))
	c.CryptBlocks(dec, dec)
	unp, err := pkcs7pad.Unpad(dec)
	if err != nil {
		return "", err
	}

	decUnp, err := base64.StdEncoding.DecodeString(string(unp))
	if err != nil {
		return "", err
	}

	return string(decUnp), nil
}

func unlockEncrypt(s string, sec string) (string, error) {
	decSec, err := base64.StdEncoding.DecodeString(sec)
	if err != nil {
		return "", err
	}

	byteString := []byte(s)
	paddedString := pkcs7pad.Pad(byteString, aes.BlockSize)

	c, err := aes.NewCipher(decSec)
	if err != nil {
		return "", err
	}

	cbc := cipher.NewCBCEncrypter(c, []byte("0102030405060708"))
	cbc.CryptBlocks(paddedString, paddedString)

	return base64.StdEncoding.EncodeToString(paddedString), nil
}

func unlockCalcSign(s string, sec string) (string, error) {
	h := hmac.New(sha1.New, []byte("2tBeoEyJTunmWUGq7bQH2Abn0k2NhhurOaqBfyxCuLVgn4AVj7swcawe53uDUno"))
	h.Write([]byte(s))
	out := h.Sum(nil)

	hexOut := hex.EncodeToString(out)

	encOut, err := unlockEncrypt(hexOut, sec)
	if err != nil {
		return "", err
	}

	return encOut, nil
}

func unlockCalcSignature(s string) string {
	sha := sha1.New()
	sha.Write([]byte(s))
	out := sha.Sum(nil)

	b64 := base64.StdEncoding.EncodeToString(out)

	return b64
}
