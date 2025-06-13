package config

type WxPayConf struct {
	MchId      string `json:"MchId"`
	SerialNo   string `json:"SerialNo"`
	APIv3Key   string `json:"APIv3Key"`
	PrivateKey string `json:"PrivateKey"`
	NotifyUrl  string `json:"NotifyUrl"`
}
