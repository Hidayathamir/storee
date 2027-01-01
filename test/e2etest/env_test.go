package e2etest

func e2eBaseURL() string {
	return "http://127.0.0.1:13001"
}

func e2eMailpitURL() string {
	return "http://127.0.0.1:18025/api/v1"
}

func apiURL(path string) string {
	return e2eBaseURL() + path
}
