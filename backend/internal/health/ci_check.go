package health

import "os"

func CICheck() {
	os.Remove("ci-check")
}
