package route

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/Hidayathamir/storee/pkg/errkit"
)

// The reason the upload proxy runs on the webserver is because the browser must use the one published app port, while MinIO stays on the internal network only.
func setupImageProxyRoute(router fiber.Router, internalEndpoint string, maxBytes int64) {
	// The reason a non-positive cap falls back here is because route.Setup callers may pass 0, which would otherwise reject every response.
	if maxBytes <= 0 {
		maxBytes = 10 * 1024 * 1024
	}
	transport := &http.Transport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{Timeout: 60 * time.Second, Transport: transport}

	handler := func(ctx *fiber.Ctx) error {
		// The reason only GET, HEAD and PUT pass is because presigned uploads and downloads need no other verb, and a narrower surface limits proxy abuse.
		method := ctx.Method()
		if method != fiber.MethodGet && method != fiber.MethodHead && method != fiber.MethodPut {
			return ctx.SendStatus(fiber.StatusMethodNotAllowed)
		}

		// The reason the bucket segment is required is because the external endpoint already carries /image, and bare /image/* would let callers reach arbitrary MinIO paths.
		path := ctx.Path()
		if !strings.HasPrefix(path, "/image/image/") {
			return ctx.SendStatus(fiber.StatusNotFound)
		}
		for _, segment := range strings.Split(path, "/") {
			if segment == ".." {
				return ctx.SendStatus(fiber.StatusBadRequest)
			}
		}

		// The reason the first /image segment is stripped is because the external endpoint carries it, so forwarding it would duplicate the bucket segment.
		targetPath := strings.TrimPrefix(path, "/image")
		target := strings.TrimSuffix(internalEndpoint, "/") + targetPath
		if query := string(ctx.Context().QueryArgs().QueryString()); query != "" {
			target += "?" + query
		}

		// The reason the raw body is read is because decoding a compressed body could expand it past the upload cap.
		body := ctx.BodyRaw()
		if int64(len(body)) > maxBytes {
			return ctx.SendStatus(fiber.StatusRequestEntityTooLarge)
		}
		bodyReader := io.Reader(bytes.NewReader(body))
		if len(body) == 0 {
			bodyReader = nil
		}
		req, err := http.NewRequestWithContext(ctx.Context(), ctx.Method(), target, bodyReader)
		if err != nil {
			// The reason the original error is dropped is because it contains the signed URL.
			return ctx.SendStatus(fiber.StatusBadRequest)
		}

		// The reason Content-Type and an explicit length are forwarded is because presigned PUT signatures in MinIO cover the signed headers, so dropping either breaks the upload.
		if contentType := ctx.Get(fiber.HeaderContentType); contentType != "" {
			req.Header.Set(fiber.HeaderContentType, contentType)
		}
		if method == fiber.MethodPut {
			req.Header.Set(fiber.HeaderIfNoneMatch, "*")
		}
		req.ContentLength = int64(len(body))

		resp, err := client.Do(req)
		if err != nil {
			return ctx.Status(fiber.StatusBadGateway).SendString("upstream unavailable")
		}
		defer func() { _ = resp.Body.Close() }()

		// The reason the response is capped is because the proxy must not buffer unbounded MinIO payloads in RAM.
		respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
		if err != nil {
			return errkit.AddFuncName(err, "route.setupImageProxyRoute")
		}
		if int64(len(respBody)) > maxBytes {
			return ctx.SendStatus(fiber.StatusBadGateway)
		}

		for _, header := range []string{fiber.HeaderContentType, fiber.HeaderETag, fiber.HeaderContentLength, fiber.HeaderLastModified, fiber.HeaderCacheControl} {
			if value := resp.Header.Get(header); value != "" {
				ctx.Set(header, value)
			}
		}
		if method == fiber.MethodHead {
			return ctx.Status(resp.StatusCode).SendString("")
		}
		return ctx.Status(resp.StatusCode).Send(respBody)
	}

	// The reason no explicit Head route is registered is because Fiber's Get already serves HEAD through the same handler.
	router.Get("/image/*", handler)
	router.Put("/image/*", handler)
}
