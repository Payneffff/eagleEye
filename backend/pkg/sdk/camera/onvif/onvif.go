package onvif

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	soapTemplate = `<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope"
  xmlns:tds="http://www.onvif.org/ver10/device/wsdl"
  xmlns:tt="http://www.onvif.org/ver10/schema"
  xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
  <s:Header>
    <Security xmlns="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">
      <UsernameToken>
        <Username>%s</Username>
        <Password Type="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-username-token-profile-1.0#PasswordDigest">%s</Password>
        <Nonce EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">%s</Nonce>
        <Created xmlns="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">%s</Created>
      </UsernameToken>
    </Security>
  </s:Header>
  <s:Body xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
    xmlns:xsd="http://www.w3.org/2001/XMLSchema">
    %s
  </s:Body>
</s:Envelope>`

	getServicesBody = `<tds:GetServices xmlns="http://www.onvif.org/ver10/device/wsdl">
      <IncludeCapability>true</IncludeCapability>
    </tds:GetServices>`

	getProfilesBody = `<trt:GetProfiles xmlns:trt="http://www.onvif.org/ver10/media/wsdl"/>`

	getStreamURI = `<trt:GetStreamUri xmlns:trt="http://www.onvif.org/ver10/media/wsdl">
      <StreamSetup>
        <tt:Stream xmlns:tt="http://www.onvif.org/ver10/schema">RTP-Unicast</tt:Stream>
        <tt:Transport xmlns:tt="http://www.onvif.org/ver10/schema">
          <tt:Protocol>RTSP</tt:Protocol>
        </tt:Transport>
      </StreamSetup>
      <ProfileToken>%s</ProfileToken>
    </trt:GetStreamUri>`

	ptzAbsoluteMoveBody = `<tptz:AbsoluteMove xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <Position>
        <tt:PanTilt xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f" y="%.2f"/>
        <tt:Zoom xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f"/>
      </Position>
      <Speed>
        <tt:PanTilt xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f" y="%.2f"/>
        <tt:Zoom xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f"/>
      </Speed>
    </tptz:AbsoluteMove>`

	ptzRelativeMoveBody = `<tptz:RelativeMove xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <Translation>
        <tt:PanTilt xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f" y="%.2f"/>
        <tt:Zoom xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f"/>
      </Translation>
      <Speed>
        <tt:PanTilt xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f" y="%.2f"/>
        <tt:Zoom xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f"/>
      </Speed>
    </tptz:RelativeMove>`

	ptzContinuousMoveBody = `<tptz:ContinuousMove xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <Velocity>
        <tt:PanTilt xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f" y="%.2f"/>
        <tt:Zoom xmlns:tt="http://www.onvif.org/ver10/schema" x="%.2f"/>
      </Velocity>
    </tptz:ContinuousMove>`

	ptzStopBody = `<tptz:Stop xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <PanTilt>true</PanTilt>
      <Zoom>true</Zoom>
    </tptz:Stop>`

	ptzSetPresetBody = `<tptz:SetPreset xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <PresetName>%s</PresetName>
    </tptz:SetPreset>`

	ptzGotoPresetBody = `<tptz:GotoPreset xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <PresetToken>%s</PresetToken>
    </tptz:GotoPreset>`

	ptzRemovePresetBody = `<tptz:RemovePreset xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
      <PresetToken>%s</PresetToken>
    </tptz:RemovePreset>`

	ptzGetPresetsBody = `<tptz:GetPresets xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl">
      <ProfileToken>%s</ProfileToken>
    </tptz:GetPresets>`
)

type Client struct {
	host     string
	port     int
	username string
	password string
	http     *http.Client
	profiles []string
	ptzURL   string
	mediaURL string
}

type DeviceConfig struct {
	IPAddress string
	Port      int
	Username  string
	Password  string
}

func NewClient(config DeviceConfig) *Client {
	return &Client{
		host:     config.IPAddress,
		port:     config.Port,
		username: config.Username,
		password: config.Password,
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Connect(ctx context.Context) error {
	c.host = strings.TrimPrefix(c.host, "http://")
	c.host = strings.TrimSuffix(c.host, "/")
	if c.port == 0 {
		c.port = 80
	}

	baseURL := fmt.Sprintf("http://%s:%d/onvif/device_service", c.host, c.port)

	body, err := c.sendRequest(ctx, baseURL, getServicesBody)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}

	c.mediaURL = c.extractServiceURL(body, "media")
	c.ptzURL = c.extractServiceURL(body, "ptz")

	if c.mediaURL == "" {
		c.mediaURL = fmt.Sprintf("http://%s:%d/onvif/media_service", c.host, c.port)
	}
	if c.ptzURL == "" {
		c.ptzURL = fmt.Sprintf("http://%s:%d/onvif/ptz_service", c.host, c.port)
	}

	if c.mediaURL != "" {
		profilesResp, err := c.sendRequest(ctx, c.mediaURL, getProfilesBody)
		if err == nil {
			c.profiles = c.extractProfileTokens(profilesResp)
		}
	}

	return nil
}

func (c *Client) GetProfiles() []string {
	return c.profiles
}

func (c *Client) GetStreamURL(ctx context.Context, protocol string) (string, error) {
	profile := "0"
	if len(c.profiles) > 0 {
		profile = c.profiles[0]
	}

	mediaURL := c.mediaURL
	if mediaURL == "" {
		mediaURL = fmt.Sprintf("http://%s:%d/onvif/media_service", c.host, c.port)
	}

	body := fmt.Sprintf(getStreamURI, profile)
	resp, err := c.sendRequest(ctx, mediaURL, body)
	if err != nil {
		return c.buildDefaultRTSPURL(), nil
	}

	url := c.extractStreamURL(resp)
	if url != "" {
		return url, nil
	}

	return c.buildDefaultRTSPURL(), nil
}

func (c *Client) PTZAbsoluteMove(ctx context.Context, pan, tilt, zoom, speedPan, speedTilt, speedZoom float64) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzAbsoluteMoveBody, profile, pan, tilt, zoom, speedPan, speedTilt, speedZoom)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) PTZRelativeMove(ctx context.Context, pan, tilt, zoom, speed float64) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzRelativeMoveBody, profile, pan, tilt, zoom, speed, speed, speed)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) PTZContinuousMove(ctx context.Context, pan, tilt, zoom float64) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzContinuousMoveBody, profile, pan, tilt, zoom)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) PTZStop(ctx context.Context) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzStopBody, profile)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) SetPreset(ctx context.Context, presetName string) (string, error) {
	if c.ptzURL == "" {
		return "", fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzSetPresetBody, profile, presetName)
	resp, err := c.sendRequest(ctx, c.ptzURL, body)
	if err != nil {
		return "", err
	}
	return c.extractPresetToken(resp), nil
}

func (c *Client) GotoPreset(ctx context.Context, presetToken string) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzGotoPresetBody, profile, presetToken)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) RemovePreset(ctx context.Context, presetToken string) error {
	if c.ptzURL == "" {
		return fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzRemovePresetBody, profile, presetToken)
	_, err := c.sendRequest(ctx, c.ptzURL, body)
	return err
}

func (c *Client) GetPresets(ctx context.Context) ([]PresetInfo, error) {
	if c.ptzURL == "" {
		return nil, fmt.Errorf("ptz service not available")
	}
	profile := c.getProfile()
	body := fmt.Sprintf(ptzGetPresetsBody, profile)
	resp, err := c.sendRequest(ctx, c.ptzURL, body)
	if err != nil {
		return nil, err
	}
	return c.parsePresets(resp), nil
}

type PresetInfo struct {
	Token string
	Name  string
}

func (c *Client) getProfile() string {
	if len(c.profiles) > 0 {
		return c.profiles[0]
	}
	return "0"
}

func (c *Client) sendRequest(ctx context.Context, url, body string) (string, error) {
	nonce := generateNonce()
	created := time.Now().UTC().Format(time.RFC3339Nano)
	digest := generateDigest(nonce, created, c.password)

	envelope := fmt.Sprintf(soapTemplate, c.username, digest, nonce, created, body)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(envelope))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("Accept", "application/soap+xml")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response failed: %w", err)
	}

	return string(respBody), nil
}

func (c *Client) buildDefaultRTSPURL() string {
	return fmt.Sprintf("rtsp://%s:%s@%s:%d/Streaming/Channels/101",
		c.username, c.password, c.host, 554)
}

func (c *Client) extractServiceURL(body, serviceType string) string {
	lower := strings.ToLower(body)
	service := strings.ToLower(serviceType)

	idx := strings.Index(lower, service+"_service")
	if idx < 0 {
		idx = strings.Index(lower, service+"/")
	}
	if idx < 0 {
		return ""
	}

	start := strings.LastIndex(lower[:idx], "http://")
	if start < 0 {
		start = strings.LastIndex(lower[:idx], "https://")
	}
	if start < 0 {
		return ""
	}

	end := strings.IndexAny(body[start:], "\"<> \t\r\n")
	if end < 0 {
		return body[start:]
	}
	return body[start : start+end]
}

func (c *Client) extractProfileTokens(body string) []string {
	var tokens []string
	lower := strings.ToLower(body)
	pos := 0
	for {
		idx := strings.Index(lower[pos:], "<tt:token>")
		if idx < 0 {
			break
		}
		start := pos + idx + len("<tt:token>")
		end := strings.Index(body[start:], "</tt:token>")
		if end < 0 {
			break
		}
		token := strings.TrimSpace(body[start : start+end])
		if token != "" {
			tokens = append(tokens, token)
		}
		pos = start + end + len("</tt:token>")
	}
	return tokens
}

func (c *Client) extractStreamURL(body string) string {
	lower := strings.ToLower(body)
	idx := strings.Index(lower, "rtsp://")
	if idx < 0 {
		return ""
	}
	end := strings.IndexAny(body[idx:], "<\"")
	if end < 0 {
		return body[idx:]
	}
	return body[idx : idx+end]
}

func (c *Client) extractPresetToken(body string) string {
	lower := strings.ToLower(body)
	idx := strings.Index(lower, "<tt:token>")
	if idx < 0 {
		return ""
	}
	start := idx + len("<tt:token>")
	end := strings.Index(body[start:], "</tt:token>")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(body[start : start+end])
}

func (c *Client) parsePresets(body string) []PresetInfo {
	var presets []PresetInfo
	lower := strings.ToLower(body)
	pos := 0
	for {
		idx := strings.Index(lower[pos:], "preset")
		if idx < 0 {
			break
		}

		chunkStart := pos + idx
		chunkEnd := strings.Index(lower[chunkStart:], "/preset")
		if chunkEnd < 0 {
			break
		}
		chunk := body[chunkStart : chunkStart+chunkEnd+len("/preset")]

		token := extractXMLElement(chunk, "token")
		name := extractXMLElement(chunk, "name")
		if token != "" {
			presets = append(presets, PresetInfo{Token: token, Name: name})
		}

		pos = chunkStart + chunkEnd + len("/preset")
	}
	return presets
}

func extractXMLElement(xmlStr, tagName string) string {
	lower := strings.ToLower(xmlStr)
	tag := strings.ToLower(tagName)
	idx := strings.Index(lower, "<"+tag)
	if idx < 0 {
		return ""
	}
	start := strings.Index(xmlStr[idx:], ">")
	if start < 0 {
		return ""
	}
	start = idx + start + 1
	end := strings.Index(lower[start:], "</"+tag+">")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(xmlStr[start : start+end])
}

func generateDigest(nonce, created, password string) string {
	nonceBytes, _ := base64.StdEncoding.DecodeString(nonce)
	raw := append(nonceBytes, []byte(created+password)...)
	hash := sha256.Sum256(raw)
	return base64.StdEncoding.EncodeToString(hash[:])
}

func generateNonce() string {
	nonce := sha256.Sum256([]byte(time.Now().Format(time.RFC3339Nano)))
	return base64.StdEncoding.EncodeToString(nonce[:16])
}
