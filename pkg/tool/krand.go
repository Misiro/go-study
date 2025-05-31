package tool

import (
	"k8s.io/apimachinery/pkg/util/rand"
	"time"
)

const (
	KC_RAND_KIND_NUM    = 0
	KC_RAND_KIND_LOWER  = 1
	KC_RAND_KINDE_UPPER = 2
	KC_RAND_KIND_ALL    = 3
)

func Krand(size int, kind int) string {
	ikind, kinds, result := kind, [][]int{{10, 48}, {26, 97}, {26, 65}}, make([]byte, size)
	isAll := kind > 2 || kind < 0
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < size; i++ {
		if isAll {
			ikind = rand.Intn(3)
		}
		scope, base := kinds[ikind][0], kinds[ikind][1]
		result[i] = uint8(base + rand.Intn(scope))
	}
	return string(result)
}
