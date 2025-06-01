package uniqueid

import (
	"fmt"
	"looklook/pkg/tool"
	"time"
)

type SnPrefix string

const (
	SN_PREFIX_HOMESTAY_ORDER SnPrefix = "HSO"
	SN_PREFIX_THIRD_PAYMENT  SnPrefix = "PMT"
)

func GenSn(snPrefix SnPrefix) string {
	return fmt.Sprintf("%s%s%s", snPrefix, time.Now().Format("20060102150405"), tool.Krand(8, tool.KC_RAND_KIND_NUM))
}
