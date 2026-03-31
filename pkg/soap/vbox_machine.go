package soap

import (
	"context"
	"encoding/xml"
	"time"
)

// IMachine 虚拟机接口封装
type IMachine struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIMachine 创建 IMachine 实例
func NewIMachine(client *Client, ref ManagedObjectRef) *IMachine {
	return &IMachine{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (m *IMachine) GetRef() ManagedObjectRef {
	return m.ref
}

// GetId 获取虚拟机 ID
func (m *IMachine) GetId(ctx context.Context) (string, error) {
	req := &GetMachineIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetId"},
		This:    m.ref,
	}

	var resp GetMachineIdResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetId", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetName 获取虚拟机名称
func (m *IMachine) GetName(ctx context.Context) (string, error) {
	req := &GetNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetName"},
		This:    m.ref,
	}

	var resp GetNameResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetName", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetName 设置虚拟机名称
func (m *IMachine) SetName(ctx context.Context, name string) error {
	req := &SetNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetName"},
		This:    m.ref,
		Name:    name,
	}

	var resp SetNameResponse
	return m.client.CallSOAP(ctx, "IMachine_SetName", req, &resp)
}

// GetDescription 获取描述
func (m *IMachine) GetDescription(ctx context.Context) (string, error) {
	req := &GetDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDescription"},
		This:    m.ref,
	}

	var resp GetDescriptionResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetDescription 设置描述
func (m *IMachine) SetDescription(ctx context.Context, description string) error {
	req := &SetDescriptionRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "SetDescription"},
		This:        m.ref,
		Description: description,
	}

	var resp SetDescriptionResponse
	return m.client.CallSOAP(ctx, "IMachine_SetDescription", req, &resp)
}

// GetState 获取虚拟机状态
func (m *IMachine) GetState(ctx context.Context) (MachineState, error) {
	req := &GetStateRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetState"},
		This:    m.ref,
	}

	var resp GetStateResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetState", req, &resp); err != nil {
		return MachineStateNull, err
	}

	return MachineState(resp.Return), nil
}

// GetStateChangeTime 获取状态变化时间
func (m *IMachine) GetStateChangeTime(ctx context.Context) (time.Time, error) {
	req := &GetStateChangeTimeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetStateChangeTime"},
		This:    m.ref,
	}

	var resp GetStateChangeTimeResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetStateChangeTime", req, &resp); err != nil {
		return time.Time{}, err
	}

	// VirtualBox 返回的是微秒级时间戳
	return time.Unix(0, resp.Return*1000), nil
}

// GetMemorySize 获取内存大小 (MB)
func (m *IMachine) GetMemorySize(ctx context.Context) (uint32, error) {
	req := &GetMemorySizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMemorySize"},
		This:    m.ref,
	}

	var resp GetMemorySizeResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetMemorySize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetMemorySize 设置内存大小
func (m *IMachine) SetMemorySize(ctx context.Context, sizeMB uint32) error {
	req := &SetMemorySizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetMemorySize"},
		This:    m.ref,
		MemorySize: sizeMB,
	}

	var resp SetMemorySizeResponse
	return m.client.CallSOAP(ctx, "IMachine_SetMemorySize", req, &resp)
}

// GetMemoryBalloonSize 获取内存气球大小
func (m *IMachine) GetMemoryBalloonSize(ctx context.Context) (uint32, error) {
	req := &GetMemoryBalloonSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMemoryBalloonSize"},
		This:    m.ref,
	}

	var resp GetMemoryBalloonSizeResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetMemoryBalloonSize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetMemoryBalloonSize 设置内存气球大小
func (m *IMachine) SetMemoryBalloonSize(ctx context.Context, sizeMB uint32) error {
	req := &SetMemoryBalloonSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetMemoryBalloonSize"},
		This:    m.ref,
		MemoryBalloonSize: sizeMB,
	}

	var resp SetMemoryBalloonSizeResponse
	return m.client.CallSOAP(ctx, "IMachine_SetMemoryBalloonSize", req, &resp)
}

// GetPageFusionEnabled 获取 Page Fusion 是否启用
func (m *IMachine) GetPageFusionEnabled(ctx context.Context) (bool, error) {
	req := &GetPageFusionEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPageFusionEnabled"},
		This:    m.ref,
	}

	var resp GetPageFusionEnabledResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetPageFusionEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// SetPageFusionEnabled 设置 Page Fusion
func (m *IMachine) SetPageFusionEnabled(ctx context.Context, enabled bool) error {
	req := &SetPageFusionEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetPageFusionEnabled"},
		This:    m.ref,
		Enabled: enabled,
	}

	var resp SetPageFusionEnabledResponse
	return m.client.CallSOAP(ctx, "IMachine_SetPageFusionEnabled", req, &resp)
}

// GetCPUCount 获取 CPU 数量
func (m *IMachine) GetCPUCount(ctx context.Context) (uint32, error) {
	req := &GetCPUCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCPUCount"},
		This:    m.ref,
	}

	var resp GetCPUCountResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetCPUCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetCPUCount 设置 CPU 数量
func (m *IMachine) SetCPUCount(ctx context.Context, count uint32) error {
	req := &SetCPUCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetCPUCount"},
		This:    m.ref,
		CPUCount: count,
	}

	var resp SetCPUCountResponse
	return m.client.CallSOAP(ctx, "IMachine_SetCPUCount", req, &resp)
}

// GetCPUExecutionCap 获取 CPU 执行上限
func (m *IMachine) GetCPUExecutionCap(ctx context.Context) (uint32, error) {
	req := &GetCPUExecutionCapRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCPUExecutionCap"},
		This:    m.ref,
	}

	var resp GetCPUExecutionCapResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetCPUExecutionCap", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetCPUExecutionCap 设置 CPU 执行上限
func (m *IMachine) SetCPUExecutionCap(ctx context.Context, cap uint32) error {
	req := &SetCPUExecutionCapRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetCPUExecutionCap"},
		This:    m.ref,
		CPUExecutionCap: cap,
	}

	var resp SetCPUExecutionCapResponse
	return m.client.CallSOAP(ctx, "IMachine_SetCPUExecutionCap", req, &resp)
}

// GetCPUHotPluggingEnabled 获取 CPU 热插拔是否启用
func (m *IMachine) GetCPUHotPluggingEnabled(ctx context.Context) (bool, error) {
	req := &GetCPUHotPluggingEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCPUHotPluggingEnabled"},
		This:    m.ref,
	}

	var resp GetCPUHotPluggingEnabledResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetCPUHotPluggingEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// SetCPUHotPluggingEnabled 设置 CPU 热插拔
func (m *IMachine) SetCPUHotPluggingEnabled(ctx context.Context, enabled bool) error {
	req := &SetCPUHotPluggingEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetCPUHotPluggingEnabled"},
		This:    m.ref,
		Enabled: enabled,
	}

	var resp SetCPUHotPluggingEnabledResponse
	return m.client.CallSOAP(ctx, "IMachine_SetCPUHotPluggingEnabled", req, &resp)
}

// GetVRAMSize 获取显存大小 (MB)
func (m *IMachine) GetVRAMSize(ctx context.Context) (uint32, error) {
	req := &GetVRAMSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetVRAMSize"},
		This:    m.ref,
	}

	var resp GetVRAMSizeResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetVRAMSize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetVRAMSize 设置显存大小
func (m *IMachine) SetVRAMSize(ctx context.Context, sizeMB uint32) error {
	req := &SetVRAMSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetVRAMSize"},
		This:    m.ref,
		VRAMSize: sizeMB,
	}

	var resp SetVRAMSizeResponse
	return m.client.CallSOAP(ctx, "IMachine_SetVRAMSize", req, &resp)
}

// GetMonitorCount 获取显示器数量
func (m *IMachine) GetMonitorCount(ctx context.Context) (uint32, error) {
	req := &GetMonitorCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMonitorCount"},
		This:    m.ref,
	}

	var resp GetMonitorCountResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetMonitorCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// SetMonitorCount 设置显示器数量
func (m *IMachine) SetMonitorCount(ctx context.Context, count uint32) error {
	req := &SetMonitorCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetMonitorCount"},
		This:    m.ref,
		MonitorCount: count,
	}

	var resp SetMonitorCountResponse
	return m.client.CallSOAP(ctx, "IMachine_SetMonitorCount", req, &resp)
}

// GetAccelerate3DEnabled 获取 3D 加速是否启用
func (m *IMachine) GetAccelerate3DEnabled(ctx context.Context) (bool, error) {
	req := &GetAccelerate3DEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAccelerate3DEnabled"},
		This:    m.ref,
	}

	var resp GetAccelerate3DEnabledResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetAccelerate3DEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// SetAccelerate3DEnabled 设置 3D 加速
func (m *IMachine) SetAccelerate3DEnabled(ctx context.Context, enabled bool) error {
	req := &SetAccelerate3DEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetAccelerate3DEnabled"},
		This:    m.ref,
		Enabled: enabled,
	}

	var resp SetAccelerate3DEnabledResponse
	return m.client.CallSOAP(ctx, "IMachine_SetAccelerate3DEnabled", req, &resp)
}

// GetAccelerate2DVideoEnabled 获取 2D 视频加速是否启用
func (m *IMachine) GetAccelerate2DVideoEnabled(ctx context.Context) (bool, error) {
	req := &GetAccelerate2DVideoEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAccelerate2DVideoEnabled"},
		This:    m.ref,
	}

	var resp GetAccelerate2DVideoEnabledResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetAccelerate2DVideoEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// SetAccelerate2DVideoEnabled 设置 2D 视频加速
func (m *IMachine) SetAccelerate2DVideoEnabled(ctx context.Context, enabled bool) error {
	req := &SetAccelerate2DVideoEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetAccelerate2DVideoEnabled"},
		This:    m.ref,
		Enabled: enabled,
	}

	var resp SetAccelerate2DVideoEnabledResponse
	return m.client.CallSOAP(ctx, "IMachine_SetAccelerate2DVideoEnabled", req, &resp)
}

// GetOSTypeId 获取操作系统类型 ID
func (m *IMachine) GetOSTypeId(ctx context.Context) (string, error) {
	req := &GetOSTypeIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOSTypeId"},
		This:    m.ref,
	}

	var resp GetOSTypeIdResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetOSTypeId", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetOSTypeId 设置操作系统类型 ID
func (m *IMachine) SetOSTypeId(ctx context.Context, osTypeId string) error {
	req := &SetOSTypeIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetOSTypeId"},
		This:    m.ref,
		OsTypeId: osTypeId,
	}

	var resp SetOSTypeIdResponse
	return m.client.CallSOAP(ctx, "IMachine_SetOSTypeId", req, &resp)
}

// GetGroups 获取虚拟机组列表
func (m *IMachine) GetGroups(ctx context.Context) ([]string, error) {
	req := &GetGroupsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGroups"},
		This:    m.ref,
	}

	var resp GetGroupsResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetGroups", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// SetGroups 设置虚拟机组
func (m *IMachine) SetGroups(ctx context.Context, groups []string) error {
	req := &SetGroupsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetGroups"},
		This:    m.ref,
		Groups:  groups,
	}

	var resp SetGroupsResponse
	return m.client.CallSOAP(ctx, "IMachine_SetGroups", req, &resp)
}

// GetGuestAdditionsVersion 获取客户机增强版本
func (m *IMachine) GetGuestAdditionsVersion(ctx context.Context) (string, error) {
	req := &GetGuestAdditionsVersionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestAdditionsVersion"},
		This:    m.ref,
	}

	var resp GetGuestAdditionsVersionResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetGuestAdditionsVersion", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetGuestAdditionsVersionStatus 获取客户机增强版本状态
func (m *IMachine) GetGuestAdditionsVersionStatus(ctx context.Context) (string, error) {
	req := &GetGuestAdditionsVersionStatusRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestAdditionsVersionStatus"},
		This:    m.ref,
	}

	var resp GetGuestAdditionsVersionStatusResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetGuestAdditionsVersionStatus", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetGuestAdditionsRunLevel 获取客户机增强运行级别
func (m *IMachine) GetGuestAdditionsRunLevel(ctx context.Context) (GuestAdditionsRunLevel, error) {
	req := &GetGuestAdditionsRunLevelRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestAdditionsRunLevel"},
		This:    m.ref,
	}

	var resp GetGuestAdditionsRunLevelResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetGuestAdditionsRunLevel", req, &resp); err != nil {
		return GuestAdditionsRunLevel_None, err
	}

	return GuestAdditionsRunLevel(resp.Return), nil
}

// GetGuestAdditionsSupportActive 获取客户机增强支持是否激活
func (m *IMachine) GetGuestAdditionsSupportActive(ctx context.Context) (bool, error) {
	req := &GetGuestAdditionsSupportActiveRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestAdditionsSupportActive"},
		This:    m.ref,
	}

	var resp GetGuestAdditionsSupportActiveResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetGuestAdditionsSupportActive", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// LaunchVMProcess 启动虚拟机进程
func (m *IMachine) LaunchVMProcess(ctx context.Context, session *ISession, typedArgs []string) (*IProgress, error) {
	req := &LaunchVMProcessRequest{
		XMLName:   xml.Name{Space: NamespaceVBox, Local: "LaunchVMProcess"},
		This:      m.ref,
		Session:   session.GetRef(),
		TypedArgs: typedArgs,
	}

	var resp LaunchVMProcessResponse
	if err := m.client.CallSOAP(ctx, "IMachine_LaunchVMProcess", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// PowerUp 启动虚拟机
func (m *IMachine) PowerUp(ctx context.Context, session *ISession) (*IProgress, error) {
	req := &PowerUpRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "PowerUp"},
		This:    m.ref,
		Session: session.GetRef(),
	}

	var resp PowerUpResponse
	if err := m.client.CallSOAP(ctx, "IMachine_PowerUp", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// PowerDown 关闭虚拟机电源
func (m *IMachine) PowerDown(ctx context.Context) (*IProgress, error) {
	req := &PowerDownRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "PowerDown"},
		This:    m.ref,
	}

	var resp PowerDownResponse
	if err := m.client.CallSOAP(ctx, "IMachine_PowerDown", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// PowerButton 按电源按钮
func (m *IMachine) PowerButton(ctx context.Context) (*IProgress, error) {
	req := &PowerButtonRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "PowerButton"},
		This:    m.ref,
	}

	var resp PowerButtonResponse
	if err := m.client.CallSOAP(ctx, "IMachine_PowerButton", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// SaveState 保存虚拟机状态
func (m *IMachine) SaveState(ctx context.Context) (*IProgress, error) {
	req := &SaveStateRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SaveState"},
		This:    m.ref,
	}

	var resp SaveStateResponse
	if err := m.client.CallSOAP(ctx, "IMachine_SaveState", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// Pause 暂停虚拟机
func (m *IMachine) Pause(ctx context.Context) error {
	req := &PauseRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "Pause"},
		This:    m.ref,
	}

	var resp PauseResponse
	return m.client.CallSOAP(ctx, "IMachine_Pause", req, &resp)
}

// Resume 恢复虚拟机
func (m *IMachine) Resume(ctx context.Context) error {
	req := &ResumeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "Resume"},
		This:    m.ref,
	}

	var resp ResumeResponse
	return m.client.CallSOAP(ctx, "IMachine_Resume", req, &resp)
}

// Reset 重置虚拟机
func (m *IMachine) Reset(ctx context.Context) error {
	req := &ResetRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "Reset"},
		This:    m.ref,
	}

	var resp ResetResponse
	return m.client.CallSOAP(ctx, "IMachine_Reset", req, &resp)
}

// RequestPause 请求暂停
func (m *IMachine) RequestPause(ctx context.Context) error {
	req := &RequestPauseRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "RequestPause"},
		This:    m.ref,
	}

	var resp RequestPauseResponse
	return m.client.CallSOAP(ctx, "IMachine_RequestPause", req, &resp)
}

// RequestHalt 请求停止
func (m *IMachine) RequestHalt(ctx context.Context, reason string) error {
	req := &RequestHaltRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "RequestHalt"},
		This:    m.ref,
		Reason:  reason,
	}

	var resp RequestHaltResponse
	return m.client.CallSOAP(ctx, "IMachine_RequestHalt", req, &resp)
}

// AcpiPowerButton 触发 ACPI 电源按钮
func (m *IMachine) AcpiPowerButton(ctx context.Context) error {
	req := &AcpiPowerButtonRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "AcpiPowerButton"},
		This:    m.ref,
	}

	var resp AcpiPowerButtonResponse
	return m.client.CallSOAP(ctx, "IMachine_AcpiPowerButton", req, &resp)
}

// AcpiSleepButton 触发 ACPI 睡眠按钮
func (m *IMachine) AcpiSleepButton(ctx context.Context) error {
	req := &AcpiSleepButtonRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "AcpiSleepButton"},
		This:    m.ref,
	}

	var resp AcpiSleepButtonResponse
	return m.client.CallSOAP(ctx, "IMachine_AcpiSleepButton", req, &resp)
}

// GetNetworkAdapter 获取网络适配器
func (m *IMachine) GetNetworkAdapter(ctx context.Context, slot uint32) (*INetworkAdapter, error) {
	req := &GetNetworkAdapterRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNetworkAdapter"},
		This:    m.ref,
		Slot:    slot,
	}

	var resp GetNetworkAdapterResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetNetworkAdapter", req, &resp); err != nil {
		return nil, err
	}

	return NewINetworkAdapter(m.client, resp.Return), nil
}

// GetStorageControllerByName 按名称获取存储控制器
func (m *IMachine) GetStorageControllerByName(ctx context.Context, name string) (*IStorageController, error) {
	req := &GetStorageControllerByNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetStorageControllerByName"},
		This:    m.ref,
		Name:    name,
	}

	var resp GetStorageControllerByNameResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetStorageControllerByName", req, &resp); err != nil {
		return nil, err
	}

	return NewIStorageController(m.client, resp.Return), nil
}

// GetStorageControllerByInstance 按实例获取存储控制器
func (m *IMachine) GetStorageControllerByInstance(ctx context.Context, storageBus int32, instance uint32) (*IStorageController, error) {
	req := &GetStorageControllerByInstanceRequest{
		XMLName:    xml.Name{Space: NamespaceVBox, Local: "GetStorageControllerByInstance"},
		This:       m.ref,
		StorageBus: storageBus,
		Instance:   instance,
	}

	var resp GetStorageControllerByInstanceResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetStorageControllerByInstance", req, &resp); err != nil {
		return nil, err
	}

	return NewIStorageController(m.client, resp.Return), nil
}

// AddStorageController 添加存储控制器
func (m *IMachine) AddStorageController(ctx context.Context, name string, storageBus int32) error {
	req := &AddStorageControllerRequest{
		XMLName:    xml.Name{Space: NamespaceVBox, Local: "AddStorageController"},
		This:       m.ref,
		Name:       name,
		StorageBus: storageBus,
	}

	var resp AddStorageControllerResponse
	return m.client.CallSOAP(ctx, "IMachine_AddStorageController", req, &resp)
}

// RemoveStorageController 移除存储控制器
func (m *IMachine) RemoveStorageController(ctx context.Context, name string) error {
	req := &RemoveStorageControllerRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "RemoveStorageController"},
		This:    m.ref,
		Name:    name,
	}

	var resp RemoveStorageControllerResponse
	return m.client.CallSOAP(ctx, "IMachine_RemoveStorageController", req, &resp)
}

// GetSnapshot 获取快照
func (m *IMachine) GetSnapshot(ctx context.Context, id string) (*ISnapshot, error) {
	req := &GetSnapshotRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSnapshot"},
		This:    m.ref,
		Id:      id,
	}

	var resp GetSnapshotResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetSnapshot", req, &resp); err != nil {
		return nil, err
	}

	return NewISnapshot(m.client, resp.Return), nil
}

// FindSnapshot 查找快照
func (m *IMachine) FindSnapshot(ctx context.Context, name string) (*ISnapshot, error) {
	req := &FindSnapshotRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "FindSnapshot"},
		This:    m.ref,
		Name:    name,
	}

	var resp FindSnapshotResponse
	if err := m.client.CallSOAP(ctx, "IMachine_FindSnapshot", req, &resp); err != nil {
		return nil, err
	}

	return NewISnapshot(m.client, resp.Return), nil
}

// GetSnapshotCount 获取快照数量
func (m *IMachine) GetSnapshotCount(ctx context.Context) (int32, error) {
	req := &GetSnapshotCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSnapshotCount"},
		This:    m.ref,
	}

	var resp GetSnapshotCountResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetSnapshotCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetSnapshotSettings 获取快照设置
func (m *IMachine) GetSnapshotSettings(ctx context.Context, id string) (*IMachine, error) {
	req := &GetSnapshotSettingsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSnapshotSettings"},
		This:    m.ref,
		Id:      id,
	}

	var resp GetSnapshotSettingsResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetSnapshotSettings", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(m.client, resp.Return), nil
}

// TakeSnapshot 创建快照
func (m *IMachine) TakeSnapshot(ctx context.Context, name, description string, pause bool) (string, *IProgress, error) {
	req := &TakeSnapshotRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "TakeSnapshot"},
		This:        m.ref,
		Name:        name,
		Description: description,
		Pause:       pause,
	}

	var resp TakeSnapshotResponse
	if err := m.client.CallSOAP(ctx, "IMachine_TakeSnapshot", req, &resp); err != nil {
		return "", nil, err
	}

	return resp.Id, NewIProgress(m.client, resp.Progress), nil
}

// DeleteSnapshot 删除快照
func (m *IMachine) DeleteSnapshot(ctx context.Context, id string) (*IProgress, error) {
	req := &DeleteSnapshotRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "DeleteSnapshot"},
		This:    m.ref,
		Id:      id,
	}

	var resp DeleteSnapshotResponse
	if err := m.client.CallSOAP(ctx, "IMachine_DeleteSnapshot", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// DeleteSnapshotRange 删除快照范围
func (m *IMachine) DeleteSnapshotRange(ctx context.Context, startId, endId string) (*IProgress, error) {
	req := &DeleteSnapshotRangeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "DeleteSnapshotRange"},
		This:    m.ref,
		StartId: startId,
		EndId:   endId,
	}

	var resp DeleteSnapshotRangeResponse
	if err := m.client.CallSOAP(ctx, "IMachine_DeleteSnapshotRange", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// RestoreSnapshot 恢复快照
func (m *IMachine) RestoreSnapshot(ctx context.Context, snapshot *ISnapshot) (*IProgress, error) {
	req := &RestoreSnapshotRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "RestoreSnapshot"},
		This:     m.ref,
		Snapshot: snapshot.GetRef(),
	}

	var resp RestoreSnapshotResponse
	if err := m.client.CallSOAP(ctx, "IMachine_RestoreSnapshot", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(m.client, resp.Return), nil
}

// GetSettingsFilePath 获取配置文件路径
func (m *IMachine) GetSettingsFilePath(ctx context.Context) (string, error) {
	req := &GetSettingsFilePathRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSettingsFilePath"},
		This:    m.ref,
	}

	var resp GetSettingsFilePathResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetSettingsFilePath", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetLogFolder 获取日志文件夹路径
func (m *IMachine) GetLogFolder(ctx context.Context) (string, error) {
	req := &GetLogFolderRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetLogFolder"},
		This:    m.ref,
	}

	var resp GetLogFolderResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetLogFolder", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetCurrentStateModified 获取当前状态是否已修改
func (m *IMachine) GetCurrentStateModified(ctx context.Context) (bool, error) {
	req := &GetCurrentStateModifiedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCurrentStateModified"},
		This:    m.ref,
	}

	var resp GetCurrentStateModifiedResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetCurrentStateModified", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetAccessible 获取虚拟机是否可访问
func (m *IMachine) GetAccessible(ctx context.Context) (bool, error) {
	req := &GetAccessibleRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAccessible"},
		This:    m.ref,
	}

	var resp GetAccessibleResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetAccessible", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetExtraData 获取额外数据
func (m *IMachine) GetExtraData(ctx context.Context, key string) (string, error) {
	req := &GetMachineExtraDataRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetExtraData"},
		This:    m.ref,
		Key:     key,
	}

	var resp GetMachineExtraDataResponse
	if err := m.client.CallSOAP(ctx, "IMachine_GetExtraData", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetExtraData 设置额外数据
func (m *IMachine) SetExtraData(ctx context.Context, key, value string) error {
	req := &SetMachineExtraDataRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetExtraData"},
		This:    m.ref,
		Key:     key,
		Value:   value,
	}

	var resp SetMachineExtraDataResponse
	return m.client.CallSOAP(ctx, "IMachine_SetExtraData", req, &resp)
}

type GetCurrentStateModifiedResponse struct {
	XMLName xml.Name `xml:"GetCurrentStateModifiedResponse"`
	Return  bool     `xml:"return"`
}
