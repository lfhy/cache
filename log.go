package cache

type Log interface {
	Printf(format string, args ...any)
	Println(args ...any)
}

var log Log

// 读取缓存的时候读取失败的日志
func SetLog(l Log) {
	log = l
}

func logf(format string, args ...any) {
	if log == nil {
		return
	}
	log.Printf(format, args...)
}

func logln(args ...any) {
	if log == nil {
		return
	}
	log.Println(args...)
}
