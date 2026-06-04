package parameterstorego

type resolveOption struct {
	useDecryption  bool
	useCache       bool
	cacheTimeout   bool
	timeoutSeconds int
}

type ResolveOption func(*resolveOption)

func Decryption(v bool) ResolveOption {
	return func(ro *resolveOption) {
		ro.useDecryption = v
	}
}

func Cache(v bool) ResolveOption {
	return func(ro *resolveOption) {
		ro.useCache = v
	}
}

func CacheTimeout(seconds int) ResolveOption {
	return func(ro *resolveOption) {
		ro.useCache = true
		ro.cacheTimeout = true
		ro.timeoutSeconds = seconds
	}
}
