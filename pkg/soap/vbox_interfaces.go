package soap

import (
	"context"
	"encoding/xml"
	"time"
)

// ISession 会话接口封装
type ISession struct {
	client *Client
	ref    ManagedObjectRef
}

// NewISession 创建 ISession 实例
func NewISession(client *Client, ref ManagedObjectRef) *ISession {
	return &ISession{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (s *ISession) GetRef() ManagedObjectRef {
	return s.ref
}

// GetState 获取会话状态
func (s *ISession) GetState(ctx context.Context) (SessionState, error) {
	req := &GetSessionStateRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetState"},
		This:    s.ref,
	}

	var resp GetSessionStateResponse
	if err := s.client.CallSOAP(ctx, "ISession_GetState", req, &resp); err != nil {
		return SessionStateNull, err
	}

	return SessionState(resp.Return), nil
}

// GetType 获取会话类型
func (s *ISession) GetType(ctx context.Context) (string, error) {
	req := &GetSessionTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetType"},
		This:    s.ref,
	}

	var resp GetSessionTypeResponse
	if err := s.client.CallSOAP(ctx, "ISession_GetType", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetName 获取会话名称
func (s *ISession) GetName(ctx context.Context) (string, error) {
	req := &GetSessionNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetName"},
		This:    s.ref,
	}

	var resp GetSessionNameResponse
	if err := s.client.CallSOAP(ctx, "ISession_GetName", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetName 设置会话名称
func (s *ISession) SetName(ctx context.Context, name string) error {
	req := &SetSessionNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetName"},
		This:    s.ref,
		Name:    name,
	}

	var resp SetSessionNameResponse
	return s.client.CallSOAP(ctx, "ISession_SetName", req, &resp)
}

// GetMachine 获取会话关联的虚拟机
func (s *ISession) GetMachine(ctx context.Context) (*IMachine, error) {
	req := &GetSessionMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMachine"},
		This:    s.ref,
	}

	var resp GetSessionMachineResponse
	if err := s.client.CallSOAP(ctx, "ISession_GetMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(s.client, resp.Return), nil
}

// GetConsole 获取会话控制台
func (s *ISession) GetConsole(ctx context.Context) (*IConsole, error) {
	req := &GetSessionConsoleRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetConsole"},
		This:    s.ref,
	}

	var resp GetSessionConsoleResponse
	if err := s.client.CallSOAP(ctx, "ISession_GetConsole", req, &resp); err != nil {
		return nil, err
	}

	return NewIConsole(s.client, resp.Return), nil
}

// UnlockMachine 解锁虚拟机
func (s *ISession) UnlockMachine(ctx context.Context) error {
	req := &UnlockMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "UnlockMachine"},
		This:    s.ref,
	}

	var resp UnlockMachineResponse
	return s.client.CallSOAP(ctx, "ISession_UnlockMachine", req, &resp)
}

// IConsole 控制台接口封装
type IConsole struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIConsole 创建 IConsole 实例
func NewIConsole(client *Client, ref ManagedObjectRef) *IConsole {
	return &IConsole{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (c *IConsole) GetRef() ManagedObjectRef {
	return c.ref
}

// GetSession 获取控制台会话
func (c *IConsole) GetSession(ctx context.Context) (*ISession, error) {
	req := &GetConsoleSessionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSession"},
		This:    c.ref,
	}

	var resp GetConsoleSessionResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetSession", req, &resp); err != nil {
		return nil, err
	}

	return NewISession(c.client, resp.Return), nil
}

// GetMachine 获取控制台虚拟机
func (c *IConsole) GetMachine(ctx context.Context) (*IMachine, error) {
	req := &GetConsoleMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMachine"},
		This:    c.ref,
	}

	var resp GetConsoleMachineResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(c.client, resp.Return), nil
}

// GetState 获取控制台状态
func (c *IConsole) GetState(ctx context.Context) (MachineState, error) {
	req := &GetConsoleStateRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetState"},
		This:    c.ref,
	}

	var resp GetConsoleStateResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetState", req, &resp); err != nil {
		return MachineStateNull, err
	}

	return MachineState(resp.Return), nil
}

// GetPowerUPCount 获取启动次数
func (c *IConsole) GetPowerUPCount(ctx context.Context) (uint32, error) {
	req := &GetPowerUPCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPowerUPCount"},
		This:    c.ref,
	}

	var resp GetPowerUPCountResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetPowerUPCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetStartTime 获取启动时间
func (c *IConsole) GetStartTime(ctx context.Context) (int64, error) {
	req := &GetStartTimeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetStartTime"},
		This:    c.ref,
	}

	var resp GetStartTimeResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetStartTime", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetDisplay 获取显示对象
func (c *IConsole) GetDisplay(ctx context.Context) (*IDisplay, error) {
	req := &GetDisplayRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDisplay"},
		This:    c.ref,
	}

	var resp GetDisplayResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetDisplay", req, &resp); err != nil {
		return nil, err
	}

	return NewIDisplay(c.client, resp.Return), nil
}

// GetMouse 获取鼠标对象
func (c *IConsole) GetMouse(ctx context.Context) (*IMouse, error) {
	req := &GetMouseRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMouse"},
		This:    c.ref,
	}

	var resp GetMouseResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetMouse", req, &resp); err != nil {
		return nil, err
	}

	return NewIMouse(c.client, resp.Return), nil
}

// GetKeyboard 获取键盘对象
func (c *IConsole) GetKeyboard(ctx context.Context) (*IKeyboard, error) {
	req := &GetKeyboardRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetKeyboard"},
		This:    c.ref,
	}

	var resp GetKeyboardResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetKeyboard", req, &resp); err != nil {
		return nil, err
	}

	return NewIKeyboard(c.client, resp.Return), nil
}

// GetDebugger 获取调试器对象
func (c *IConsole) GetDebugger(ctx context.Context) (*IDebugger, error) {
	req := &GetDebuggerRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDebugger"},
		This:    c.ref,
	}

	var resp GetDebuggerResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetDebugger", req, &resp); err != nil {
		return nil, err
	}

	return NewIDebugger(c.client, resp.Return), nil
}

// GetUSBDevices 获取 USB 设备列表
func (c *IConsole) GetUSBDevices(ctx context.Context) ([]*IUSBDevice, error) {
	req := &GetConsoleUSBDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetUSBDevices"},
		This:    c.ref,
	}

	var resp GetConsoleUSBDevicesResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetUSBDevices", req, &resp); err != nil {
		return nil, err
	}

	devices := make([]*IUSBDevice, 0, len(resp.Return))
	for _, ref := range resp.Return {
		devices = append(devices, NewIUSBDevice(c.client, ref))
	}

	return devices, nil
}

// GetAttachedUSBDevices 获取已连接的 USB 设备列表
func (c *IConsole) GetAttachedUSBDevices(ctx context.Context) ([]*IUSBDevice, error) {
	req := &GetAttachedUSBDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAttachedUSBDevices"},
		This:    c.ref,
	}

	var resp GetAttachedUSBDevicesResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetAttachedUSBDevices", req, &resp); err != nil {
		return nil, err
	}

	devices := make([]*IUSBDevice, 0, len(resp.Return))
	for _, ref := range resp.Return {
		devices = append(devices, NewIUSBDevice(c.client, ref))
	}

	return devices, nil
}

// AttachUSBDevice 连接 USB 设备
func (c *IConsole) AttachUSBDevice(ctx context.Context, device *IUSBDevice) error {
	req := &AttachUSBDeviceRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "AttachUSBDevice"},
		This:    c.ref,
		Id:      device.GetRef(),
	}

	var resp AttachUSBDeviceResponse
	return c.client.CallSOAP(ctx, "IConsole_AttachUSBDevice", req, &resp)
}

// DetachUSBDevice 断开 USB 设备
func (c *IConsole) DetachUSBDevice(ctx context.Context, device *IUSBDevice) error {
	req := &DetachUSBDeviceRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "DetachUSBDevice"},
		This:    c.ref,
		Id:      device.GetRef(),
	}

	var resp DetachUSBDeviceResponse
	return c.client.CallSOAP(ctx, "IConsole_DetachUSBDevice", req, &resp)
}

// GetGuest 获取客户机对象
func (c *IConsole) GetGuest(ctx context.Context) (*IGuest, error) {
	req := &GetGuestRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuest"},
		This:    c.ref,
	}

	var resp GetGuestResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetGuest", req, &resp); err != nil {
		return nil, err
	}

	return NewIGuest(c.client, resp.Return), nil
}

// GetRemoteDisplayServer 获取远程显示服务器
func (c *IConsole) GetRemoteDisplayServer(ctx context.Context) (*IRemoteDisplayServer, error) {
	req := &GetRemoteDisplayServerRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRemoteDisplayServer"},
		This:    c.ref,
	}

	var resp GetRemoteDisplayServerResponse
	if err := c.client.CallSOAP(ctx, "IConsole_GetRemoteDisplayServer", req, &resp); err != nil {
		return nil, err
	}

	return NewIRemoteDisplayServer(c.client, resp.Return), nil
}

// IDisplay 显示接口封装
type IDisplay struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIDisplay 创建 IDisplay 实例
func NewIDisplay(client *Client, ref ManagedObjectRef) *IDisplay {
	return &IDisplay{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (d *IDisplay) GetRef() ManagedObjectRef {
	return d.ref
}

// GetScreenResolution 获取屏幕分辨率
func (d *IDisplay) GetScreenResolution(ctx context.Context, screenId uint32) (width, height, bitsPerPixel uint32, err error) {
	req := &GetScreenResolutionRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "GetScreenResolution"},
		This:     d.ref,
		ScreenId: screenId,
	}

	var resp GetScreenResolutionResponse
	if err := d.client.CallSOAP(ctx, "IDisplay_GetScreenResolution", req, &resp); err != nil {
		return 0, 0, 0, err
	}

	return resp.Width, resp.Height, resp.BitsPerPixel, nil
}

// SetVideoModeHint 设置视频模式提示
func (d *IDisplay) SetVideoModeHint(ctx context.Context, screenId uint32, enabled bool, width, height, bitsPerPixel uint32) error {
	req := &SetVideoModeHintRequest{
		XMLName:      xml.Name{Space: NamespaceVBox, Local: "SetVideoModeHint"},
		This:         d.ref,
		ScreenId:     screenId,
		Enabled:      enabled,
		Width:        width,
		Height:       height,
		BitsPerPixel: bitsPerPixel,
	}

	var resp SetVideoModeHintResponse
	return d.client.CallSOAP(ctx, "IDisplay_SetVideoModeHint", req, &resp)
}

// GetVideoModeHint 获取视频模式提示
func (d *IDisplay) GetVideoModeHint(ctx context.Context, screenId uint32) (enabled bool, width, height, bitsPerPixel uint32, err error) {
	req := &GetVideoModeHintRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "GetVideoModeHint"},
		This:     d.ref,
		ScreenId: screenId,
	}

	var resp GetVideoModeHintResponse
	if err := d.client.CallSOAP(ctx, "IDisplay_GetVideoModeHint", req, &resp); err != nil {
		return false, 0, 0, 0, err
	}

	return resp.Enabled, resp.Width, resp.Height, resp.BitsPerPixel, nil
}

// TakeScreenShot 截取屏幕截图
func (d *IDisplay) TakeScreenShot(ctx context.Context, screenId uint32, width, height uint32) ([]byte, error) {
	req := &TakeScreenShotRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "TakeScreenShot"},
		This:     d.ref,
		ScreenId: screenId,
		Width:    width,
		Height:   height,
	}

	var resp TakeScreenShotResponse
	if err := d.client.CallSOAP(ctx, "IDisplay_TakeScreenShot", req, &resp); err != nil {
		return nil, err
	}

	return resp.ScreenData, nil
}

// TakeScreenShotToArray 截取屏幕截图到数组
func (d *IDisplay) TakeScreenShotToArray(ctx context.Context, screenId uint32, width, height uint32) ([]byte, error) {
	return d.TakeScreenShot(ctx, screenId, width, height)
}

// GetScreenShot 获取屏幕截图
func (d *IDisplay) GetScreenShot(ctx context.Context, screenId uint32, width, height uint32) ([]byte, error) {
	return d.TakeScreenShot(ctx, screenId, width, height)
}

// NotifyScaleFactorChange 通知缩放因子变化
func (d *IDisplay) NotifyScaleFactorChange(ctx context.Context, screenId uint32, factorX, factorY uint32) error {
	req := &NotifyScaleFactorChangeRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "NotifyScaleFactorChange"},
		This:     d.ref,
		ScreenId: screenId,
		FactorX:  factorX,
		FactorY:  factorY,
	}

	var resp NotifyScaleFactorChangeResponse
	return d.client.CallSOAP(ctx, "IDisplay_NotifyScaleFactorChange", req, &resp)
}

// NotifyHiDPIOutputPolicyChange 通知 HiDPI 输出策略变化
func (d *IDisplay) NotifyHiDPIOutputPolicyChange(ctx context.Context, hiDPIOutputPolicy bool) error {
	req := &NotifyHiDPIOutputPolicyChangeRequest{
		XMLName:          xml.Name{Space: NamespaceVBox, Local: "NotifyHiDPIOutputPolicyChange"},
		This:             d.ref,
		HiDPIOutputPolicy: hiDPIOutputPolicy,
	}

	var resp NotifyHiDPIOutputPolicyChangeResponse
	return d.client.CallSOAP(ctx, "IDisplay_NotifyHiDPIOutputPolicyChange", req, &resp)
}

// InvalidateAndUpdate 无效化并更新
func (d *IDisplay) InvalidateAndUpdate(ctx context.Context) error {
	req := &InvalidateAndUpdateRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "InvalidateAndUpdate"},
		This:    d.ref,
	}

	var resp InvalidateAndUpdateResponse
	return d.client.CallSOAP(ctx, "IDisplay_InvalidateAndUpdate", req, &resp)
}

// InvalidateAndUpdateScreen 无效化并更新屏幕
func (d *IDisplay) InvalidateAndUpdateScreen(ctx context.Context, screenId uint32) error {
	req := &InvalidateAndUpdateScreenRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "InvalidateAndUpdateScreen"},
		This:     d.ref,
		ScreenId: screenId,
	}

	var resp InvalidateAndUpdateScreenResponse
	return d.client.CallSOAP(ctx, "IDisplay_InvalidateAndUpdateScreen", req, &resp)
}

// GetVisibleAreaResolution 获取可见区域分辨率
func (d *IDisplay) GetVisibleAreaResolution(ctx context.Context, screenId uint32) (width, height uint32, err error) {
	req := &GetVisibleAreaResolutionRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "GetVisibleAreaResolution"},
		This:     d.ref,
		ScreenId: screenId,
	}

	var resp GetVisibleAreaResolutionResponse
	if err := d.client.CallSOAP(ctx, "IDisplay_GetVisibleAreaResolution", req, &resp); err != nil {
		return 0, 0, err
	}

	return resp.Width, resp.Height, nil
}

// SetVisibleAreaResolution 设置可见区域分辨率
func (d *IDisplay) SetVisibleAreaResolution(ctx context.Context, screenId uint32, width, height uint32) error {
	req := &SetVisibleAreaResolutionRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "SetVisibleAreaResolution"},
		This:     d.ref,
		ScreenId: screenId,
		Width:    width,
		Height:   height,
	}

	var resp SetVisibleAreaResolutionResponse
	return d.client.CallSOAP(ctx, "IDisplay_SetVisibleAreaResolution", req, &resp)
}

// GetScreenCount 获取屏幕数量
func (d *IDisplay) GetScreenCount(ctx context.Context) (uint32, error) {
	req := &GetScreenCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetScreenCount"},
		This:    d.ref,
	}

	var resp GetScreenCountResponse
	if err := d.client.CallSOAP(ctx, "IDisplay_GetScreenCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// ReconfigureVM 重新配置虚拟机
func (d *IDisplay) ReconfigureVM(ctx context.Context) error {
	req := &ReconfigureVMRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "ReconfigureVM"},
		This:    d.ref,
	}

	var resp ReconfigureVMResponse
	return d.client.CallSOAP(ctx, "IDisplay_ReconfigureVM", req, &resp)
}

// SetViewportSHMode 设置视口 SH 模式
func (d *IDisplay) SetViewportSHMode(ctx context.Context, screenId uint32, mode int32) error {
	req := &SetViewportSHModeRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "SetViewportSHMode"},
		This:     d.ref,
		ScreenId: screenId,
		Mode:     mode,
	}

	var resp SetViewportSHModeResponse
	return d.client.CallSOAP(ctx, "IDisplay_SetViewportSHMode", req, &resp)
}

// SetViewportSHSize 设置视口 SH 大小
func (d *IDisplay) SetViewportSHSize(ctx context.Context, screenId uint32, width, height uint32) error {
	req := &SetViewportSHSizeRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "SetViewportSHSize"},
		This:     d.ref,
		ScreenId: screenId,
		Width:    width,
		Height:   height,
	}

	var resp SetViewportSHSizeResponse
	return d.client.CallSOAP(ctx, "IDisplay_SetViewportSHSize", req, &resp)
}

// IProgress 进度接口封装
type IProgress struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIProgress 创建 IProgress 实例
func NewIProgress(client *Client, ref ManagedObjectRef) *IProgress {
	return &IProgress{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (p *IProgress) GetRef() ManagedObjectRef {
	return p.ref
}

// GetPercentComplete 获取完成百分比
func (p *IProgress) GetPercentComplete(ctx context.Context) (uint32, error) {
	req := &GetPercentCompleteRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPercentComplete"},
		This:    p.ref,
	}

	var resp GetPercentCompleteResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetPercentComplete", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetCompleted 获取是否完成
func (p *IProgress) GetCompleted(ctx context.Context) (bool, error) {
	req := &GetCompletedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCompleted"},
		This:    p.ref,
	}

	var resp GetCompletedResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetCompleted", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetCancel 获取是否取消
func (p *IProgress) GetCancel(ctx context.Context) (bool, error) {
	req := &GetCancelRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCancel"},
		This:    p.ref,
	}

	var resp GetCancelResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetCancel", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// SetCancel 设置取消标志
func (p *IProgress) SetCancel(ctx context.Context, cancel bool) error {
	req := &SetCancelRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetCancel"},
		This:    p.ref,
		Cancel:  cancel,
	}

	var resp SetCancelResponse
	return p.client.CallSOAP(ctx, "IProgress_SetCancel", req, &resp)
}

// GetResultCode 获取结果码
func (p *IProgress) GetResultCode(ctx context.Context) (int32, error) {
	req := &GetResultCodeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetResultCode"},
		This:    p.ref,
	}

	var resp GetResultCodeResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetResultCode", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetErrorInfo 获取错误信息
func (p *IProgress) GetErrorInfo(ctx context.Context) (*IErrorInfo, error) {
	req := &GetErrorInfoRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetErrorInfo"},
		This:    p.ref,
	}

	var resp GetErrorInfoResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetErrorInfo", req, &resp); err != nil {
		return nil, err
	}

	return NewIErrorInfo(p.client, resp.Return), nil
}

// GetDescription 获取描述
func (p *IProgress) GetDescription(ctx context.Context) (string, error) {
	req := &GetProgressDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDescription"},
		This:    p.ref,
	}

	var resp GetProgressDescriptionResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetOperation 获取当前操作
func (p *IProgress) GetOperation(ctx context.Context) (uint32, error) {
	req := &GetOperationRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOperation"},
		This:    p.ref,
	}

	var resp GetOperationResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetOperation", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetOperationCount 获取操作总数
func (p *IProgress) GetOperationCount(ctx context.Context) (uint32, error) {
	req := &GetOperationCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOperationCount"},
		This:    p.ref,
	}

	var resp GetOperationCountResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetOperationCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetOperationDescription 获取操作描述
func (p *IProgress) GetOperationDescription(ctx context.Context) (string, error) {
	req := &GetOperationDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOperationDescription"},
		This:    p.ref,
	}

	var resp GetOperationDescriptionResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetOperationDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetTimeRemaining 获取剩余时间（毫秒）
func (p *IProgress) GetTimeRemaining(ctx context.Context) (uint32, error) {
	req := &GetTimeRemainingRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetTimeRemaining"},
		This:    p.ref,
	}

	var resp GetTimeRemainingResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetTimeRemaining", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetTimeElapsed 获取已用时间（毫秒）
func (p *IProgress) GetTimeElapsed(ctx context.Context) (uint32, error) {
	req := &GetTimeElapsedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetTimeElapsed"},
		This:    p.ref,
	}

	var resp GetTimeElapsedResponse
	if err := p.client.CallSOAP(ctx, "IProgress_GetTimeElapsed", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// WaitForCompletion 等待完成
func (p *IProgress) WaitForCompletion(ctx context.Context, timeout int32) error {
	req := &WaitForCompletionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "WaitForCompletion"},
		This:    p.ref,
		Timeout: timeout,
	}

	var resp WaitForCompletionResponse
	return p.client.CallSOAP(ctx, "IProgress_WaitForCompletion", req, &resp)
}

// WaitForRemoteCompletion 等待远程完成
func (p *IProgress) WaitForRemoteCompletion(ctx context.Context, timeout int32) error {
	req := &WaitForRemoteCompletionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "WaitForRemoteCompletion"},
		This:    p.ref,
		Timeout: timeout,
	}

	var resp WaitForRemoteCompletionResponse
	return p.client.CallSOAP(ctx, "IProgress_WaitForRemoteCompletion", req, &resp)
}

// ISnapshot 快照接口封装
type ISnapshot struct {
	client *Client
	ref    ManagedObjectRef
}

// NewISnapshot 创建 ISnapshot 实例
func NewISnapshot(client *Client, ref ManagedObjectRef) *ISnapshot {
	return &ISnapshot{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (s *ISnapshot) GetRef() ManagedObjectRef {
	return s.ref
}

// GetId 获取快照 ID
func (s *ISnapshot) GetId(ctx context.Context) (string, error) {
	req := &GetSnapshotIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetId"},
		This:    s.ref,
	}

	var resp GetSnapshotIdResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetId", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetName 获取快照名称
func (s *ISnapshot) GetName(ctx context.Context) (string, error) {
	req := &GetSnapshotNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetName"},
		This:    s.ref,
	}

	var resp GetSnapshotNameResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetName", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetName 设置快照名称
func (s *ISnapshot) SetName(ctx context.Context, name string) error {
	req := &SetSnapshotNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetName"},
		This:    s.ref,
		Name:    name,
	}

	var resp SetSnapshotNameResponse
	return s.client.CallSOAP(ctx, "ISnapshot_SetName", req, &resp)
}

// GetDescription 获取快照描述
func (s *ISnapshot) GetDescription(ctx context.Context) (string, error) {
	req := &GetSnapshotDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDescription"},
		This:    s.ref,
	}

	var resp GetSnapshotDescriptionResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetDescription 设置快照描述
func (s *ISnapshot) SetDescription(ctx context.Context, description string) error {
	req := &SetSnapshotDescriptionRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "SetDescription"},
		This:        s.ref,
		Description: description,
	}

	var resp SetSnapshotDescriptionResponse
	return s.client.CallSOAP(ctx, "ISnapshot_SetDescription", req, &resp)
}

// GetTimeStamp 获取快照时间戳
func (s *ISnapshot) GetTimeStamp(ctx context.Context) (time.Time, error) {
	req := &GetSnapshotTimeStampRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetTimeStamp"},
		This:    s.ref,
	}

	var resp GetSnapshotTimeStampResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetTimeStamp", req, &resp); err != nil {
		return time.Time{}, err
	}

	// VirtualBox 返回的是微秒级时间戳
	return time.Unix(0, resp.Return*1000), nil
}

// GetOnline 获取是否在线快照
func (s *ISnapshot) GetOnline(ctx context.Context) (bool, error) {
	req := &GetOnlineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOnline"},
		This:    s.ref,
	}

	var resp GetOnlineResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetOnline", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetChildren 获取子快照列表
func (s *ISnapshot) GetChildren(ctx context.Context) ([]*ISnapshot, error) {
	req := &GetSnapshotChildrenRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetChildren"},
		This:    s.ref,
	}

	var resp GetSnapshotChildrenResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetChildren", req, &resp); err != nil {
		return nil, err
	}

	children := make([]*ISnapshot, 0, len(resp.Return))
	for _, ref := range resp.Return {
		children = append(children, NewISnapshot(s.client, ref))
	}

	return children, nil
}

// GetMachine 获取快照对应的虚拟机
func (s *ISnapshot) GetMachine(ctx context.Context) (*IMachine, error) {
	req := &GetSnapshotMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMachine"},
		This:    s.ref,
	}

	var resp GetSnapshotMachineResponse
	if err := s.client.CallSOAP(ctx, "ISnapshot_GetMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(s.client, resp.Return), nil
}

// IErrorInfo 错误信息接口
type IErrorInfo struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIErrorInfo 创建 IErrorInfo 实例
func NewIErrorInfo(client *Client, ref ManagedObjectRef) *IErrorInfo {
	return &IErrorInfo{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (e *IErrorInfo) GetRef() ManagedObjectRef {
	return e.ref
}

// GetResultCode 获取结果码
func (e *IErrorInfo) GetResultCode(ctx context.Context) (int32, error) {
	req := &GetErrorInfoResultCodeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetResultCode"},
		This:    e.ref,
	}

	var resp GetErrorInfoResultCodeResponse
	if err := e.client.CallSOAP(ctx, "IErrorInfo_GetResultCode", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetInterfaceID 获取接口 ID
func (e *IErrorInfo) GetInterfaceID(ctx context.Context) (string, error) {
	req := &GetInterfaceIDRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetInterfaceID"},
		This:    e.ref,
	}

	var resp GetInterfaceIDResponse
	if err := e.client.CallSOAP(ctx, "IErrorInfo_GetInterfaceID", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetComponent 获取组件
func (e *IErrorInfo) GetComponent(ctx context.Context) (string, error) {
	req := &GetComponentRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetComponent"},
		This:    e.ref,
	}

	var resp GetComponentResponse
	if err := e.client.CallSOAP(ctx, "IErrorInfo_GetComponent", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetText 获取错误文本
func (e *IErrorInfo) GetText(ctx context.Context) (string, error) {
	req := &GetTextRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetText"},
		This:    e.ref,
	}

	var resp GetTextResponse
	if err := e.client.CallSOAP(ctx, "IErrorInfo_GetText", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetCalleeIID 获取调用者 IID
func (e *IErrorInfo) GetCalleeIID(ctx context.Context) (string, error) {
	req := &GetCalleeIIDRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCalleeIID"},
		This:    e.ref,
	}

	var resp GetCalleeIIDResponse
	if err := e.client.CallSOAP(ctx, "IErrorInfo_GetCalleeIID", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}
// GetSnapshotMachineRequest 获取快照虚拟机请求
type GetSnapshotMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetSnapshotMachineResponse 获取快照虚拟机响应
type GetSnapshotMachineResponse struct {
	XMLName xml.Name       `xml:"GetMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetErrorInfoResultCodeRequest 获取错误信息结果码请求
type GetErrorInfoResultCodeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetErrorInfoResultCodeResponse 获取错误信息结果码响应
type GetErrorInfoResultCodeResponse struct {
	XMLName xml.Name `xml:"GetResultCodeResponse"`
	Return  int32    `xml:"return"`
}

// GetInterfaceIDRequest 获取接口 ID 请求
type GetInterfaceIDRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetInterfaceIDResponse 获取接口 ID 响应
type GetInterfaceIDResponse struct {
	XMLName xml.Name `xml:"GetInterfaceIDResponse"`
	Return  string   `xml:"return"`
}

// GetComponentRequest 获取组件请求
type GetComponentRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetComponentResponse 获取组件响应
type GetComponentResponse struct {
	XMLName xml.Name `xml:"GetComponentResponse"`
	Return  string   `xml:"return"`
}

// GetTextRequest 获取文本请求
type GetTextRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetTextResponse 获取文本响应
type GetTextResponse struct {
	XMLName xml.Name `xml:"GetTextResponse"`
	Return  string   `xml:"return"`
}

// GetCalleeIIDRequest 获取调用者 IID 请求
type GetCalleeIIDRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetCalleeIIDResponse 获取调用者 IID 响应
type GetCalleeIIDResponse struct {
	XMLName xml.Name `xml:"GetCalleeIIDResponse"`
	Return  string   `xml:"return"`
}

// IMouse 鼠标接口
type IMouse struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIMouse 创建 IMouse 实例
func NewIMouse(client *Client, ref ManagedObjectRef) *IMouse {
	return &IMouse{client: client, ref: ref}
}

// GetRef 获取对象引用
func (m *IMouse) GetRef() ManagedObjectRef {
	return m.ref
}

// IKeyboard 键盘接口
type IKeyboard struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIKeyboard 创建 IKeyboard 实例
func NewIKeyboard(client *Client, ref ManagedObjectRef) *IKeyboard {
	return &IKeyboard{client: client, ref: ref}
}

// GetRef 获取对象引用
func (k *IKeyboard) GetRef() ManagedObjectRef {
	return k.ref
}

// IDebugger 调试器接口
type IDebugger struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIDebugger 创建 IDebugger 实例
func NewIDebugger(client *Client, ref ManagedObjectRef) *IDebugger {
	return &IDebugger{client: client, ref: ref}
}

// GetRef 获取对象引用
func (d *IDebugger) GetRef() ManagedObjectRef {
	return d.ref
}

// IRemoteDisplayServer 远程显示服务器接口
type IRemoteDisplayServer struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIRemoteDisplayServer 创建 IRemoteDisplayServer 实例
func NewIRemoteDisplayServer(client *Client, ref ManagedObjectRef) *IRemoteDisplayServer {
	return &IRemoteDisplayServer{client: client, ref: ref}
}

// GetRef 获取对象引用
func (r *IRemoteDisplayServer) GetRef() ManagedObjectRef {
	return r.ref
}

// IGuest 客户机接口
type IGuest struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIGuest 创建 IGuest 实例
func NewIGuest(client *Client, ref ManagedObjectRef) *IGuest {
	return &IGuest{client: client, ref: ref}
}

// GetRef 获取对象引用
func (g *IGuest) GetRef() ManagedObjectRef {
	return g.ref
}
