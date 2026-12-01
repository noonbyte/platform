package configs

import "strings"

type ProxyConfiguration struct {
	Proxies []string
}

type AppConfiguration struct {
	Name string

	Host string
	Port int

	Environment string

	Domain string

	Proxy ProxyConfiguration
}

func GetAppConfiguration() *AppConfiguration {
	return &AppConfiguration{
		Name: GetEnv("APP_NAME", "backend"),
		Host: GetEnv("APP_HOST", "0.0.0.0"),
		Port: GetEnvAsInt("APP_PORT", 8080),

		Environment: GetEnv("APP_ENVIRONMENT", "production"),

		Domain: GetEnv("APP_DOMAIN", "localhost"),
		Proxy: ProxyConfiguration{
			Proxies: parseProxies(GetEnv("APP_PROXIES", "")),
		},
	}
}

func parseProxies(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	var proxies []string

	for proxy := range strings.SplitSeq(value, ",") {
		proxy = strings.TrimSpace(proxy)

		if proxy == "" {
			continue
		}

		proxies = append(proxies, proxy)
	}

	return proxies
}
