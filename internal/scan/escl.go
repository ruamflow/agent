package scan

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ruamflow/agent/internal/fault"
)

// escl speaks the driverless scan protocol of network scanners (Mopria eSCL).
type escl struct {
	find   func(context.Context) ([]Device, error) // Device.ID is the base address
	client *http.Client
	retry  time.Duration
}

func (e *escl) List(ctx context.Context) ([]Device, error) { return e.find(ctx) }

func (e *escl) Scan(ctx context.Context, device string, o Options, page func([]byte)) error {
	list, err := e.find(ctx)
	if err != nil {
		return err
	}
	// Only addresses found on the network, never one a site made up.
	var d *Device
	for i := range list {
		if list[i].ID == device {
			d = &list[i]
		}
	}
	if d == nil {
		return fault.ScannerMissing
	}
	source := "Platen"
	if d.Feeder {
		source = "Feeder"
	}
	color := map[string]string{"bw": "BlackAndWhite1", "gray": "Grayscale8", "colour": "RGB24"}[o.Mode]
	settings := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<scan:ScanSettings xmlns:scan="http://schemas.hp.com/imaging/escl/2011/05/03" xmlns:pwg="http://www.pwg.org/schemas/2010/12/sm">
<pwg:Version>2.0</pwg:Version><scan:Intent>Document</scan:Intent>
<pwg:InputSource>%s</pwg:InputSource><scan:ColorMode>%s</scan:ColorMode>
<scan:XResolution>%d</scan:XResolution><scan:YResolution>%d</scan:YResolution>
<pwg:DocumentFormat>image/jpeg</pwg:DocumentFormat><scan:DocumentFormatExt>image/jpeg</scan:DocumentFormatExt>
<scan:Duplex>%t</scan:Duplex></scan:ScanSettings>`, source, color, o.DPI, o.DPI, o.Duplex && d.Duplex)
	res, err := e.do(ctx, http.MethodPost, device+"/ScanJobs", settings)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return fault.ScannerBusy
	}
	base, err := url.Parse(device + "/ScanJobs")
	if err != nil {
		return err
	}
	at, err := base.Parse(res.Header.Get("Location"))
	if err != nil {
		return err
	}
	at.Scheme, at.Host = base.Scheme, base.Host // scanners often answer with a name that does not resolve
	job := strings.TrimSuffix(at.String(), "/")
	defer func() {
		stop, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if res, err := e.do(stop, http.MethodDelete, job, ""); err == nil {
			res.Body.Close()
		}
	}()
	pages, tries := 0, 0
	for {
		res, err := e.do(ctx, http.MethodGet, job+"/NextDocument", "")
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, 200<<20))
		res.Body.Close()
		switch {
		case err != nil:
			return err
		case res.StatusCode == http.StatusOK:
			page(b)
			pages, tries = pages+1, 0
			if source == "Platen" {
				return nil
			}
		case res.StatusCode == http.StatusNotFound && pages > 0:
			return nil
		case res.StatusCode == http.StatusServiceUnavailable && tries < 60:
			tries++
			select {
			case <-time.After(e.retry):
			case <-ctx.Done():
				return ctx.Err()
			}
		default:
			return fault.ScanFailed
		}
	}
}

func (e *escl) do(ctx context.Context, method, url, body string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != "" {
		req.Header.Set("Content-Type", "text/xml")
	}
	return e.client.Do(req)
}
