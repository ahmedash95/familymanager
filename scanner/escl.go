// Package scanner talks eSCL (AirScan) to a network scanner.
package scanner

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const (
	SourceFlatbed = "flatbed"
	SourceFeeder  = "feeder"

	ColorModeColor     = "color"
	ColorModeGrayscale = "grayscale"
)

const (
	maxXMLBytes  = 1 << 20
	maxPageBytes = 100 << 20
	maxPages     = 100

	statusTimeout = 12 * time.Second
	pageTimeout   = 3 * time.Minute

	// eSCL measures regions in 1/300 inch; this is A4.
	a4Width, a4Height = 2480, 3508
)

// RetryDelay is how long to wait when the printer says a page isn't ready yet.
var RetryDelay = time.Second

var errOtherHost = errors.New("redirect to another host refused")

type Options struct {
	Source     string
	ColorMode  string
	Resolution int64
}

type inputCaps struct {
	MaxWidth    int64    `xml:"MaxWidth"`
	MaxHeight   int64    `xml:"MaxHeight"`
	ColorModes  []string `xml:"SettingProfiles>SettingProfile>ColorModes>ColorMode"`
	Resolutions []int64  `xml:"SettingProfiles>SettingProfile>SupportedResolutions>DiscreteResolutions>DiscreteResolution>XResolution"`
}

type Capabilities struct {
	XMLName xml.Name   `xml:"ScannerCapabilities"`
	Version string     `xml:"Version"`
	Model   string     `xml:"MakeAndModel"`
	Flatbed *inputCaps `xml:"Platen>PlatenInputCaps"`
	Feeder  *inputCaps `xml:"Adf>AdfSimplexInputCaps"`
}

type Status struct {
	XMLName  xml.Name `xml:"ScannerStatus"`
	State    string   `xml:"State"`
	AdfState string   `xml:"AdfState"`
}

type Client struct {
	base *url.URL
	http *http.Client
}

// NormalizeAddress turns what a person types (an IP, a hostname or a URL) into the
// printer's base URL.
func NormalizeAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" {
		return "", errors.New("enter the printer's address")
	}
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, " \t") {
		return "", errors.New("enter an IP address or hostname, such as 192.168.1.50")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("only http and https addresses are allowed")
	}
	if u.User != nil {
		return "", errors.New("the address can't contain a username or password")
	}
	return u.Scheme + "://" + u.Host, nil
}

func New(address string) (*Client, error) {
	if strings.TrimSpace(address) == "" {
		return nil, &Error{Code: NotConfigured}
	}
	normalized, err := NormalizeAddress(address)
	if err != nil {
		return nil, &Error{Code: NotScanner, Err: err}
	}
	base, err := url.Parse(normalized)
	if err != nil {
		return nil, &Error{Code: NotScanner, Err: err}
	}

	return &Client{base: base, http: &http.Client{
		Transport: &http.Transport{
			DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			TLSHandshakeTimeout: 5 * time.Second,
			IdleConnTimeout:     30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Hostname() != base.Hostname() || len(via) >= 3 {
				return errOtherHost
			}
			return nil
		},
	}}, nil
}

func (c *Client) Capabilities(ctx context.Context) (Capabilities, error) {
	var caps Capabilities
	err := c.getXML(ctx, "/eSCL/ScannerCapabilities", &caps)
	if err == nil && caps.Flatbed == nil && caps.Feeder == nil {
		err = &Error{Code: NotScanner}
	}
	return caps, err
}

func (c *Client) Status(ctx context.Context) (Status, error) {
	var status Status
	err := c.getXML(ctx, "/eSCL/ScannerStatus", &status)
	return status, err
}

// Problem reports what stops the printer from scanning from source, if anything.
func (s Status) Problem(source string) error {
	switch {
	case strings.Contains(s.AdfState, "Jam"), strings.Contains(s.AdfState, "Mispick"):
		return &Error{Code: PaperJam}
	case strings.Contains(s.AdfState, "HatchOpen"), strings.Contains(s.AdfState, "CoverOpen"):
		if source == SourceFeeder {
			return &Error{Code: CoverOpen}
		}
	}
	switch s.State {
	case "Processing", "Testing":
		return &Error{Code: Busy}
	case "Stopped", "Down":
		return &Error{Code: NeedsAttention}
	}
	if source == SourceFeeder && s.AdfState == "ScannerAdfEmpty" {
		return &Error{Code: FeederEmpty}
	}
	return nil
}

func (c *Client) Ready(ctx context.Context, source string) error {
	status, err := c.Status(ctx)
	if err != nil {
		return err
	}
	return status.Problem(source)
}

// Scan runs one job and passes each JPEG page to onPage as soon as it arrives, so
// pages already received survive a later failure.
func (c *Client) Scan(ctx context.Context, opts Options, onPage func([]byte) error) error {
	caps, err := c.Capabilities(ctx)
	if err != nil {
		return err
	}
	settings, err := scanSettings(caps, opts)
	if err != nil {
		return err
	}
	job, err := c.startJob(ctx, opts.Source, settings)
	if err != nil {
		return err
	}

	finished := false
	defer func() {
		if !finished {
			c.cancelJob(context.WithoutCancel(ctx), job)
		}
	}()

	count := 0
	for count < maxPages {
		page, err := c.nextPage(ctx, job)
		if err != nil {
			return c.explain(ctx, opts.Source, err)
		}
		if page == nil {
			finished = true
			break
		}
		if err := onPage(page); err != nil {
			return err
		}
		count++
	}

	// A feeder also answers "no more pages" when it stops on a jam.
	if opts.Source == SourceFeeder && finished {
		if status, err := c.Status(ctx); err == nil {
			if code := CodeOf(status.Problem(opts.Source)); code == PaperJam || code == CoverOpen {
				return &Error{Code: code}
			}
		}
	}
	if count == 0 {
		if opts.Source == SourceFeeder {
			return &Error{Code: FeederEmpty}
		}
		return &Error{Code: NeedsAttention}
	}
	return nil
}

func (c *Client) startJob(ctx context.Context, source, settings string) (*url.URL, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base.JoinPath("/eSCL/ScanJobs").String(), strings.NewReader(settings))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/xml")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxXMLBytes))

	switch resp.StatusCode {
	case http.StatusCreated, http.StatusOK:
	case http.StatusConflict, http.StatusServiceUnavailable:
		if err := c.Ready(ctx, source); err != nil {
			return nil, err
		}
		return nil, &Error{Code: Busy}
	default:
		return nil, &Error{Code: Rejected, Err: fmt.Errorf("printer answered %d", resp.StatusCode)}
	}

	// Printers often name themselves by a .local host the server can't resolve, so only
	// the path is used. That also keeps requests on the configured host.
	location, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || !strings.Contains(location.Path, "/ScanJobs/") {
		return nil, &Error{Code: Rejected, Err: errors.New("printer returned no job address")}
	}
	return c.base.JoinPath(location.Path), nil
}

// nextPage returns nil once the job has no more pages.
func (c *Client) nextPage(ctx context.Context, job *url.URL) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()

	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.JoinPath("NextDocument").String(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, &Error{Code: ConnectionLost, Err: err}
		}
		page, err := readLimited(resp.Body, maxPageBytes)
		_ = resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusOK:
			if err != nil {
				return nil, &Error{Code: ConnectionLost, Err: err}
			}
			if !bytes.HasPrefix(page, []byte{0xFF, 0xD8}) {
				return nil, &Error{Code: Rejected, Err: errors.New("printer did not send a JPEG page")}
			}
			return page, nil
		case http.StatusNotFound, http.StatusGone:
			return nil, nil
		case http.StatusServiceUnavailable:
			select {
			case <-ctx.Done():
				return nil, &Error{Code: ConnectionLost, Err: ctx.Err()}
			case <-time.After(RetryDelay):
			}
		default:
			return nil, &Error{Code: ConnectionLost, Err: fmt.Errorf("printer answered %d", resp.StatusCode)}
		}
	}
}

// explain replaces a lost connection with the paper problem behind it, when the
// printer can still be asked.
func (c *Client) explain(ctx context.Context, source string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if CodeOf(err) != ConnectionLost {
		return err
	}
	if status, statusErr := c.Status(ctx); statusErr == nil {
		if code := CodeOf(status.Problem(source)); code == PaperJam || code == CoverOpen {
			return &Error{Code: code, Err: err}
		}
	}
	return err
}

func (c *Client) cancelJob(ctx context.Context, job *url.URL) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, job.String(), nil)
	if err != nil {
		return
	}
	if resp, err := c.http.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}

func (c *Client) getXML(ctx context.Context, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base.JoinPath(path).String(), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return unreachable(ctx, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusServiceUnavailable:
		return &Error{Code: Busy}
	case resp.StatusCode != http.StatusOK:
		return &Error{Code: NotScanner, Err: fmt.Errorf("answered %d", resp.StatusCode)}
	}
	data, err := readLimited(resp.Body, maxXMLBytes)
	if errors.Is(err, errTooLarge) {
		return &Error{Code: NotScanner, Err: err}
	}
	if err != nil {
		return unreachable(ctx, err)
	}
	if err := xml.Unmarshal(data, out); err != nil {
		return &Error{Code: NotScanner, Err: err}
	}
	return nil
}

func unreachable(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err()
	}
	if errors.Is(err, errOtherHost) {
		return &Error{Code: NotScanner, Err: err}
	}
	return &Error{Code: Unreachable, Err: err}
}

var errTooLarge = errors.New("response is too large")

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, errTooLarge
	}
	return data, err
}

func scanSettings(caps Capabilities, opts Options) (string, error) {
	input, inputSource := caps.Flatbed, "Platen"
	if opts.Source == SourceFeeder {
		input, inputSource = caps.Feeder, "Feeder"
	}
	if input == nil {
		return "", &Error{Code: Rejected, Err: fmt.Errorf("printer has no %s", opts.Source)}
	}

	colorMode := "RGB24"
	if opts.ColorMode == ColorModeGrayscale {
		colorMode = "Grayscale8"
	}
	if len(input.ColorModes) > 0 && !slices.Contains(input.ColorModes, colorMode) {
		colorMode = input.ColorModes[len(input.ColorModes)-1]
	}

	version := caps.Version
	if version == "" || strings.ContainsAny(version, "<>&") {
		version = "2.0"
	}
	resolution := closestResolution(input.Resolutions, opts.Resolution)

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<scan:ScanSettings xmlns:scan="http://schemas.hp.com/imaging/escl/2011/05/03" xmlns:pwg="http://www.pwg.org/schemas/2010/12/sm">
  <pwg:Version>%s</pwg:Version>
  <pwg:ScanRegions>
    <pwg:ScanRegion>
      <pwg:ContentRegionUnits>escl:ThreeHundredthsOfInches</pwg:ContentRegionUnits>
      <pwg:XOffset>0</pwg:XOffset>
      <pwg:YOffset>0</pwg:YOffset>
      <pwg:Width>%d</pwg:Width>
      <pwg:Height>%d</pwg:Height>
    </pwg:ScanRegion>
  </pwg:ScanRegions>
  <pwg:InputSource>%s</pwg:InputSource>
  <scan:ColorMode>%s</scan:ColorMode>
  <pwg:DocumentFormat>image/jpeg</pwg:DocumentFormat>
  <scan:DocumentFormatExt>image/jpeg</scan:DocumentFormatExt>
  <scan:XResolution>%d</scan:XResolution>
  <scan:YResolution>%d</scan:YResolution>
</scan:ScanSettings>`, version, atMost(a4Width, input.MaxWidth), atMost(a4Height, input.MaxHeight),
		inputSource, colorMode, resolution, resolution), nil
}

func atMost(want, limit int64) int64 {
	if limit > 0 && limit < want {
		return limit
	}
	return want
}

// closestResolution picks the highest supported resolution that isn't above want: the
// feeder, for example, often stops at 300 dpi.
func closestResolution(supported []int64, want int64) int64 {
	if len(supported) == 0 {
		return want
	}
	best := slices.Min(supported)
	for _, dpi := range supported {
		if dpi <= want && dpi > best {
			best = dpi
		}
	}
	return best
}
