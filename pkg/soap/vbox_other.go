package soap

import (
	"context"
	"encoding/xml"
)

// IHost 主机接口封装
type IHost struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIHost 创建 IHost 实例
func NewIHost(client *Client, ref ManagedObjectRef) *IHost {
	return &IHost{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (h *IHost) GetRef() ManagedObjectRef {
	return h.ref
}

// GetMemorySize 获取主机内存大小 (bytes)
func (h *IHost) GetMemorySize(ctx context.Context) (uint64, error) {
	req := &GetHostMemorySizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMemorySize"},
		This:    h.ref,
	}

	var resp GetHostMemorySizeResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetMemorySize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMemoryAvailable 获取可用内存 (bytes)
func (h *IHost) GetMemoryAvailable(ctx context.Context) (uint64, error) {
	req := &GetMemoryAvailableRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMemoryAvailable"},
		This:    h.ref,
	}

	var resp GetMemoryAvailableResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetMemoryAvailable", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetProcessorCount 获取处理器数量
func (h *IHost) GetProcessorCount(ctx context.Context) (uint32, error) {
	req := &GetHostProcessorCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorCount"},
		This:    h.ref,
	}

	var resp GetHostProcessorCountResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetProcessorSpeed 获取处理器速度 (MHz)
func (h *IHost) GetProcessorSpeed(ctx context.Context) (uint32, error) {
	req := &GetHostProcessorSpeedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorSpeed"},
		This:    h.ref,
	}

	var resp GetHostProcessorSpeedResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorSpeed", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetProcessorOnlineCoreCount 获取在线核心数量
func (h *IHost) GetProcessorOnlineCoreCount(ctx context.Context) (uint32, error) {
	req := &GetProcessorOnlineCoreCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorOnlineCoreCount"},
		This:    h.ref,
	}

	var resp GetProcessorOnlineCoreCountResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorOnlineCoreCount", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetProcessorDescription 获取处理器描述
func (h *IHost) GetProcessorDescription(ctx context.Context) (string, error) {
	req := &GetProcessorDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorDescription"},
		This:    h.ref,
	}

	var resp GetProcessorDescriptionResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetProcessorFeature 获取处理器特性
func (h *IHost) GetProcessorFeature(ctx context.Context, feature string) (bool, error) {
	req := &GetProcessorFeatureRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorFeature"},
		This:    h.ref,
		Feature: feature,
	}

	var resp GetProcessorFeatureResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorFeature", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetOperatingSystem 获取操作系统名称
func (h *IHost) GetOperatingSystem(ctx context.Context) (string, error) {
	req := &GetOperatingSystemRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOperatingSystem"},
		This:    h.ref,
	}

	var resp GetOperatingSystemResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetOperatingSystem", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetOSVersion 获取操作系统版本
func (h *IHost) GetOSVersion(ctx context.Context) (string, error) {
	req := &GetOSVersionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOSVersion"},
		This:    h.ref,
	}

	var resp GetOSVersionResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetOSVersion", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetArchitecture 获取架构
func (h *IHost) GetArchitecture(ctx context.Context) (string, error) {
	req := &GetArchitectureRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetArchitecture"},
		This:    h.ref,
	}

	var resp GetArchitectureResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetArchitecture", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetBootTime 获取启动时间
func (h *IHost) GetBootTime(ctx context.Context) (int64, error) {
	req := &GetBootTimeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetBootTime"},
		This:    h.ref,
	}

	var resp GetBootTimeResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetBootTime", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetLastShutdownTime 获取最后关闭时间
func (h *IHost) GetLastShutdownTime(ctx context.Context) (int64, error) {
	req := &GetLastShutdownTimeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetLastShutdownTime"},
		This:    h.ref,
	}

	var resp GetLastShutdownTimeResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetLastShutdownTime", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetForegroundProcess 获取前台进程
func (h *IHost) GetForegroundProcess(ctx context.Context) (uint32, error) {
	req := &GetForegroundProcessRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetForegroundProcess"},
		This:    h.ref,
	}

	var resp GetForegroundProcessResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetForegroundProcess", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetForegroundProcessName 获取前台进程名称
func (h *IHost) GetForegroundProcessName(ctx context.Context) (string, error) {
	req := &GetForegroundProcessNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetForegroundProcessName"},
		This:    h.ref,
	}

	var resp GetForegroundProcessNameResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetForegroundProcessName", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetNetworkInterfaces 获取网络接口列表
func (h *IHost) GetNetworkInterfaces(ctx context.Context) ([]HostNetworkInterface, error) {
	req := &GetNetworkInterfacesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNetworkInterfaces"},
		This:    h.ref,
	}

	var resp GetNetworkInterfacesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetNetworkInterfaces", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetHardDisks 获取主机硬盘列表
func (h *IHost) GetHardDisks(ctx context.Context) ([]HostDiskPartition, error) {
	req := &GetHardDisksRequest2{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHardDisks"},
		This:    h.ref,
	}

	var resp GetHardDisksResponse2
	if err := h.client.CallSOAP(ctx, "IHost_GetHardDisks", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetDVDDevices 获取 DVD 设备列表
func (h *IHost) GetDVDDevices(ctx context.Context) ([]HostDVDDrive, error) {
	req := &GetDVDDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDVDDevices"},
		This:    h.ref,
	}

	var resp GetDVDDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetDVDDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetFloppyDevices 获取软盘设备列表
func (h *IHost) GetFloppyDevices(ctx context.Context) ([]HostFloppyDrive, error) {
	req := &GetFloppyDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetFloppyDevices"},
		This:    h.ref,
	}

	var resp GetFloppyDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetFloppyDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetUSBDevices 获取 USB 设备列表
func (h *IHost) GetUSBDevices(ctx context.Context) ([]USBDevice, error) {
	req := &GetUSBDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetUSBDevices"},
		This:    h.ref,
	}

	var resp GetUSBDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetUSBDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetUSBDeviceFilters 获取 USB 设备过滤器列表
func (h *IHost) GetUSBDeviceFilters(ctx context.Context) ([]*IHostUSBDeviceFilter, error) {
	req := &GetUSBDeviceFiltersRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetUSBDeviceFilters"},
		This:    h.ref,
	}

	var resp GetUSBDeviceFiltersResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetUSBDeviceFilters", req, &resp); err != nil {
		return nil, err
	}

	filters := make([]*IHostUSBDeviceFilter, 0, len(resp.Return))
	for _, ref := range resp.Return {
		filters = append(filters, NewIHostUSBDeviceFilter(h.client, ref))
	}

	return filters, nil
}

// CreateUSBDeviceFilter 创建 USB 设备过滤器
func (h *IHost) CreateUSBDeviceFilter(ctx context.Context) (*IHostUSBDeviceFilter, error) {
	req := &CreateUSBDeviceFilterRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "CreateUSBDeviceFilter"},
		This:    h.ref,
	}

	var resp CreateUSBDeviceFilterResponse
	if err := h.client.CallSOAP(ctx, "IHost_CreateUSBDeviceFilter", req, &resp); err != nil {
		return nil, err
	}

	return NewIHostUSBDeviceFilter(h.client, resp.Return), nil
}

// InsertUSBDeviceFilter 插入 USB 设备过滤器
func (h *IHost) InsertUSBDeviceFilter(ctx context.Context, position uint32, filter *IHostUSBDeviceFilter) error {
	req := &InsertUSBDeviceFilterRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "InsertUSBDeviceFilter"},
		This:     h.ref,
		Position: position,
		Filter:   filter.GetRef(),
	}

	var resp InsertUSBDeviceFilterResponse
	return h.client.CallSOAP(ctx, "IHost_InsertUSBDeviceFilter", req, &resp)
}

// RemoveUSBDeviceFilter 移除 USB 设备过滤器
func (h *IHost) RemoveUSBDeviceFilter(ctx context.Context, position uint32) error {
	req := &RemoveUSBDeviceFilterRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "RemoveUSBDeviceFilter"},
		This:     h.ref,
		Position: position,
	}

	var resp RemoveUSBDeviceFilterResponse
	return h.client.CallSOAP(ctx, "IHost_RemoveUSBDeviceFilter", req, &resp)
}

// UpdateUSBDeviceFilters 更新 USB 设备过滤器
func (h *IHost) UpdateUSBDeviceFilters(ctx context.Context) error {
	req := &UpdateUSBDeviceFiltersRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "UpdateUSBDeviceFilters"},
		This:    h.ref,
	}

	var resp UpdateUSBDeviceFiltersResponse
	return h.client.CallSOAP(ctx, "IHost_UpdateUSBDeviceFilters", req, &resp)
}

// GetSerialPorts 获取串口列表
func (h *IHost) GetSerialPorts(ctx context.Context) ([]HostSerialPort, error) {
	req := &GetSerialPortsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSerialPorts"},
		This:    h.ref,
	}

	var resp GetSerialPortsResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetSerialPorts", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetParallelPorts 获取并口列表
func (h *IHost) GetParallelPorts(ctx context.Context) ([]HostParallelPort, error) {
	req := &GetParallelPortsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetParallelPorts"},
		This:    h.ref,
	}

	var resp GetParallelPortsResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetParallelPorts", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetAudioInputs 获取音频输入列表
func (h *IHost) GetAudioInputs(ctx context.Context) ([]HostAudioInput, error) {
	req := &GetAudioInputsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAudioInputs"},
		This:    h.ref,
	}

	var resp GetAudioInputsResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetAudioInputs", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetAudioOutputs 获取音频输出列表
func (h *IHost) GetAudioOutputs(ctx context.Context) ([]HostAudioOutput, error) {
	req := &GetAudioOutputsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAudioOutputs"},
		This:    h.ref,
	}

	var resp GetAudioOutputsResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetAudioOutputs", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetPCIAddress 获取 PCI 地址
func (h *IHost) GetPCIAddress(ctx context.Context, name string) (string, error) {
	req := &GetPCIAddressRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPCIAddress"},
		This:    h.ref,
		Name:    name,
	}

	var resp GetPCIAddressResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetPCIAddress", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetPCIDevices 获取 PCI 设备列表
func (h *IHost) GetPCIDevices(ctx context.Context) ([]PCIDevice, error) {
	req := &GetPCIDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPCIDevices"},
		This:    h.ref,
	}

	var resp GetPCIDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetPCIDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetPCIDevicePlug 获取 PCI 设备插拔信息
func (h *IHost) GetPCIDevicePlug(ctx context.Context) (PCIDevicePlug, error) {
	req := &GetPCIDevicePlugRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPCIDevicePlug"},
		This:    h.ref,
	}

	var resp GetPCIDevicePlugResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetPCIDevicePlug", req, &resp); err != nil {
		return PCIDevicePlug{}, err
	}

	return resp.Return, nil
}

// FindUSBDevice 查找 USB 设备
func (h *IHost) FindUSBDevice(ctx context.Context, id string) (*IUSBDevice, error) {
	req := &FindUSBDeviceRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "FindUSBDevice"},
		This:    h.ref,
		Id:      id,
	}

	var resp FindUSBDeviceResponse
	if err := h.client.CallSOAP(ctx, "IHost_FindUSBDevice", req, &resp); err != nil {
		return nil, err
	}

	return NewIUSBDevice(h.client, resp.Return), nil
}

// FindUSBDeviceByFilters 通过过滤器查找 USB 设备
func (h *IHost) FindUSBDeviceByFilters(ctx context.Context, vendorId, productId uint16, manufacturer, product, serial, remote string) (*IUSBDevice, error) {
	req := &FindUSBDeviceByFiltersRequest{
		XMLName:    xml.Name{Space: NamespaceVBox, Local: "FindUSBDeviceByFilters"},
		This:       h.ref,
		VendorId:   vendorId,
		ProductId:  productId,
		Manufacturer: manufacturer,
		Product:    product,
		Serial:     serial,
		Remote:     remote,
	}

	var resp FindUSBDeviceByFiltersResponse
	if err := h.client.CallSOAP(ctx, "IHost_FindUSBDeviceByFilters", req, &resp); err != nil {
		return nil, err
	}

	return NewIUSBDevice(h.client, resp.Return), nil
}

// GetPerformanceCollector 获取性能收集器
func (h *IHost) GetPerformanceCollector(ctx context.Context) (*IPerformanceCollector, error) {
	req := &GetPerformanceCollectorRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetPerformanceCollector"},
		This:    h.ref,
	}

	var resp GetPerformanceCollectorResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetPerformanceCollector", req, &resp); err != nil {
		return nil, err
	}

	return NewIPerformanceCollector(h.client, resp.Return), nil
}

// GetDHCPServers 获取 DHCP 服务器列表
func (h *IHost) GetDHCPServers(ctx context.Context) ([]*IDHCPServer, error) {
	req := &GetDHCPServersRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDHCPServers"},
		This:    h.ref,
	}

	var resp GetDHCPServersResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetDHCPServers", req, &resp); err != nil {
		return nil, err
	}

	servers := make([]*IDHCPServer, 0, len(resp.Return))
	for _, ref := range resp.Return {
		servers = append(servers, NewIDHCPServer(h.client, ref))
	}

	return servers, nil
}

// CreateDHCPServer 创建 DHCP 服务器
func (h *IHost) CreateDHCPServer(ctx context.Context, name string) (*IDHCPServer, error) {
	req := &CreateDHCPServerRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "CreateDHCPServer"},
		This:    h.ref,
		Name:    name,
	}

	var resp CreateDHCPServerResponse
	if err := h.client.CallSOAP(ctx, "IHost_CreateDHCPServer", req, &resp); err != nil {
		return nil, err
	}

	return NewIDHCPServer(h.client, resp.Return), nil
}

// RemoveDHCPServer 移除 DHCP 服务器
func (h *IHost) RemoveDHCPServer(ctx context.Context, server *IDHCPServer) error {
	req := &RemoveDHCPServerRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "RemoveDHCPServer"},
		This:    h.ref,
		Server:  server.GetRef(),
	}

	var resp RemoveDHCPServerResponse
	return h.client.CallSOAP(ctx, "IHost_RemoveDHCPServer", req, &resp)
}

// GetGraphicsAdapters 获取图形适配器列表
func (h *IHost) GetGraphicsAdapters(ctx context.Context) ([]GraphicsAdapter, error) {
	req := &GetGraphicsAdaptersRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGraphicsAdapters"},
		This:    h.ref,
	}

	var resp GetGraphicsAdaptersResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetGraphicsAdapters", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetGuestAdditionsISO 获取客户机增强 ISO 路径
func (h *IHost) GetGuestAdditionsISO(ctx context.Context) (string, error) {
	req := &GetGuestAdditionsISORequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestAdditionsISO"},
		This:    h.ref,
	}

	var resp GetGuestAdditionsISOResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetGuestAdditionsISO", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetNumaNodes 获取 NUMA 节点列表
func (h *IHost) GetNumaNodes(ctx context.Context) ([]HostNumaNode, error) {
	req := &GetNumaNodesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNumaNodes"},
		This:    h.ref,
	}

	var resp GetNumaNodesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetNumaNodes", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetNumaNodeMemoryBalloonSize 获取 NUMA 节点内存气球大小
func (h *IHost) GetNumaNodeMemoryBalloonSize(ctx context.Context, nodeID uint32) (uint32, error) {
	req := &GetNumaNodeMemoryBalloonSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNumaNodeMemoryBalloonSize"},
		This:    h.ref,
		NodeID:  nodeID,
	}

	var resp GetNumaNodeMemoryBalloonSizeResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetNumaNodeMemoryBalloonSize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetVideoCaptureDevices 获取视频捕捉设备列表
func (h *IHost) GetVideoCaptureDevices(ctx context.Context) ([]VideoCaptureDevice, error) {
	req := &GetVideoCaptureDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetVideoCaptureDevices"},
		This:    h.ref,
	}

	var resp GetVideoCaptureDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetVideoCaptureDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetWebCamDevices 获取网络摄像头设备列表
func (h *IHost) GetWebCamDevices(ctx context.Context) ([]WebCamDevice, error) {
	req := &GetWebCamDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetWebCamDevices"},
		This:    h.ref,
	}

	var resp GetWebCamDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetWebCamDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetRawPCIDevices 获取原始 PCI 设备列表
func (h *IHost) GetRawPCIDevices(ctx context.Context) ([]RawPCIDevice, error) {
	req := &GetRawPCIDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRawPCIDevices"},
		This:    h.ref,
	}

	var resp GetRawPCIDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetRawPCIDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// GetRawPCIDevice 获取原始 PCI 设备
func (h *IHost) GetRawPCIDevice(ctx context.Context, name string) (RawPCIDevice, error) {
	req := &GetRawPCIDeviceRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRawPCIDevice"},
		This:    h.ref,
		Name:    name,
	}

	var resp GetRawPCIDeviceResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetRawPCIDevice", req, &resp); err != nil {
		return RawPCIDevice{}, err
	}

	return resp.Return, nil
}

// GetRawPCIDeviceDependentDevices 获取原始 PCI 设备依赖设备
func (h *IHost) GetRawPCIDeviceDependentDevices(ctx context.Context, name string) ([]string, error) {
	req := &GetRawPCIDeviceDependentDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRawPCIDeviceDependentDevices"},
		This:    h.ref,
		Name:    name,
	}

	var resp GetRawPCIDeviceDependentDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetRawPCIDeviceDependentDevices", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// CanAttachRawPCIDevices 检查是否可以附加原始 PCI 设备
func (h *IHost) CanAttachRawPCIDevices(ctx context.Context) (bool, error) {
	req := &CanAttachRawPCIDevicesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "CanAttachRawPCIDevices"},
		This:    h.ref,
	}

	var resp CanAttachRawPCIDevicesResponse
	if err := h.client.CallSOAP(ctx, "IHost_CanAttachRawPCIDevices", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetDetails 获取主机详情
func (h *IHost) GetDetails(ctx context.Context) (string, error) {
	req := &GetDetailsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDetails"},
		This:    h.ref,
	}

	var resp GetDetailsResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetDetails", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetHypervisor 获取虚拟机管理程序类型
func (h *IHost) GetHypervisor(ctx context.Context) (string, error) {
	req := &GetHypervisorRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHypervisor"},
		This:    h.ref,
	}

	var resp GetHypervisorResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetHypervisor", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetHardwareVirtEx 获取硬件虚拟化是否可用
func (h *IHost) GetHardwareVirtEx(ctx context.Context) (bool, error) {
	req := &GetHardwareVirtExRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHardwareVirtEx"},
		This:    h.ref,
	}

	var resp GetHardwareVirtExResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetHardwareVirtEx", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetHardwareVirtExSupported 获取硬件虚拟化是否支持
func (h *IHost) GetHardwareVirtExSupported(ctx context.Context) (bool, error) {
	req := &GetHardwareVirtExSupportedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHardwareVirtExSupported"},
		This:    h.ref,
	}

	var resp GetHardwareVirtExSupportedResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetHardwareVirtExSupported", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetNestedPagingSupported 获取嵌套分页是否支持
func (h *IHost) GetNestedPagingSupported(ctx context.Context) (bool, error) {
	req := &GetNestedPagingSupportedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNestedPagingSupported"},
		This:    h.ref,
	}

	var resp GetNestedPagingSupportedResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetNestedPagingSupported", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetNestedPagingEnabled 获取嵌套分页是否启用
func (h *IHost) GetNestedPagingEnabled(ctx context.Context) (bool, error) {
	req := &GetNestedPagingEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetNestedPagingEnabled"},
		This:    h.ref,
	}

	var resp GetNestedPagingEnabledResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetNestedPagingEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetLargePagesSupported 获取大页是否支持
func (h *IHost) GetLargePagesSupported(ctx context.Context) (bool, error) {
	req := &GetLargePagesSupportedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetLargePagesSupported"},
		This:    h.ref,
	}

	var resp GetLargePagesSupportedResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetLargePagesSupported", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetLargePagesEnabled 获取大页是否启用
func (h *IHost) GetLargePagesEnabled(ctx context.Context) (bool, error) {
	req := &GetLargePagesEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetLargePagesEnabled"},
		This:    h.ref,
	}

	var resp GetLargePagesEnabledResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetLargePagesEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetProcessorUseLargePages 获取处理器是否使用大页
func (h *IHost) GetProcessorUseLargePages(ctx context.Context) (bool, error) {
	req := &GetProcessorUseLargePagesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorUseLargePages"},
		This:    h.ref,
	}

	var resp GetProcessorUseLargePagesResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorUseLargePages", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetProcessorHWVirtExSupported 获取处理器硬件虚拟化是否支持
func (h *IHost) GetProcessorHWVirtExSupported(ctx context.Context) (bool, error) {
	req := &GetProcessorHWVirtExSupportedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorHWVirtExSupported"},
		This:    h.ref,
	}

	var resp GetProcessorHWVirtExSupportedResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorHWVirtExSupported", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetProcessorHWVirtExEnabled 获取处理器硬件虚拟化是否启用
func (h *IHost) GetProcessorHWVirtExEnabled(ctx context.Context) (bool, error) {
	req := &GetProcessorHWVirtExEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorHWVirtExEnabled"},
		This:    h.ref,
	}

	var resp GetProcessorHWVirtExEnabledResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorHWVirtExEnabled", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// GetProcessorHWVirtExActive 获取处理器硬件虚拟化是否激活
func (h *IHost) GetProcessorHWVirtExActive(ctx context.Context) (bool, error) {
	req := &GetProcessorHWVirtExActiveRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetProcessorHWVirtExActive"},
		This:    h.ref,
	}

	var resp GetProcessorHWVirtExActiveResponse
	if err := h.client.CallSOAP(ctx, "IHost_GetProcessorHWVirtExActive", req, &resp); err != nil {
		return false, err
	}

	return resp.Return, nil
}

// ISystemProperties 系统属性接口
type ISystemProperties struct {
	client *Client
	ref    ManagedObjectRef
}

// NewISystemProperties 创建 ISystemProperties 实例
func NewISystemProperties(client *Client, ref ManagedObjectRef) *ISystemProperties {
	return &ISystemProperties{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (s *ISystemProperties) GetRef() ManagedObjectRef {
	return s.ref
}

// GetDefaultMachineFolder 获取默认虚拟机文件夹
func (s *ISystemProperties) GetDefaultMachineFolder(ctx context.Context) (string, error) {
	req := &GetDefaultMachineFolderRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDefaultMachineFolder"},
		This:    s.ref,
	}

	var resp GetDefaultMachineFolderResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetDefaultMachineFolder", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetVRAMSize 获取默认显存大小
func (s *ISystemProperties) GetVRAMSize(ctx context.Context, osTypeId string) (uint32, error) {
	req := &GetVRAMSizeRequest2{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "GetVRAMSize"},
		This:     s.ref,
		OsTypeId: osTypeId,
	}

	var resp GetVRAMSizeResponse2
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetVRAMSize", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMaxNetworkAdapters 获取最大网络适配器数量
func (s *ISystemProperties) GetMaxNetworkAdapters(ctx context.Context, chipset string) (uint32, error) {
	req := &GetMaxNetworkAdaptersRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "GetMaxNetworkAdapters"},
		This:     s.ref,
		Chipset:  chipset,
	}

	var resp GetMaxNetworkAdaptersResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetMaxNetworkAdapters", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMaxBootPosition 获取最大启动位置
func (s *ISystemProperties) GetMaxBootPosition(ctx context.Context) (uint32, error) {
	req := &GetMaxBootPositionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMaxBootPosition"},
		This:    s.ref,
	}

	var resp GetMaxBootPositionResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetMaxBootPosition", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMaxSerialPorts 获取最大串口数量
func (s *ISystemProperties) GetMaxSerialPorts(ctx context.Context) (uint32, error) {
	req := &GetMaxSerialPortsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMaxSerialPorts"},
		This:    s.ref,
	}

	var resp GetMaxSerialPortsResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetMaxSerialPorts", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMaxParallelPorts 获取最大并口数量
func (s *ISystemProperties) GetMaxParallelPorts(ctx context.Context) (uint32, error) {
	req := &GetMaxParallelPortsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMaxParallelPorts"},
		This:    s.ref,
	}

	var resp GetMaxParallelPortsResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetMaxParallelPorts", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetMaxGuestMonitors 获取最大客户机显示器数量
func (s *ISystemProperties) GetMaxGuestMonitors(ctx context.Context) (uint32, error) {
	req := &GetMaxGuestMonitorsRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMaxGuestMonitors"},
		This:    s.ref,
	}

	var resp GetMaxGuestMonitorsResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetMaxGuestMonitors", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetInfo 获取系统属性信息
func (s *ISystemProperties) GetInfo(ctx context.Context) (string, error) {
	req := &GetSystemPropertiesInfoRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetInfo"},
		This:    s.ref,
	}

	var resp GetSystemPropertiesInfoResponse
	if err := s.client.CallSOAP(ctx, "ISystemProperties_GetInfo", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}
// GetDefaultMachineFolderRequest 获取默认虚拟机文件夹请求
type GetDefaultMachineFolderRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetDefaultMachineFolderResponse 获取默认虚拟机文件夹响应
type GetDefaultMachineFolderResponse struct {
	XMLName xml.Name `xml:"GetDefaultMachineFolderResponse"`
	Return  string   `xml:"return"`
}

// GetVRAMSizeRequest2 获取显存大小请求
type GetVRAMSizeRequest2 struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	OsTypeId string           `xml:"osTypeId"`
}

// GetVRAMSizeResponse2 获取显存大小响应
type GetVRAMSizeResponse2 struct {
	XMLName xml.Name `xml:"GetVRAMSizeResponse"`
	Return  uint32   `xml:"return"`
}

// GetMaxNetworkAdaptersRequest 获取最大网络适配器数量请求
type GetMaxNetworkAdaptersRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Chipset string          `xml:"chipset"`
}

// GetMaxNetworkAdaptersResponse 获取最大网络适配器数量响应
type GetMaxNetworkAdaptersResponse struct {
	XMLName xml.Name `xml:"GetMaxNetworkAdaptersResponse"`
	Return  uint32   `xml:"return"`
}

// GetMaxBootPositionRequest 获取最大启动位置请求
type GetMaxBootPositionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetMaxBootPositionResponse 获取最大启动位置响应
type GetMaxBootPositionResponse struct {
	XMLName xml.Name `xml:"GetMaxBootPositionResponse"`
	Return  uint32   `xml:"return"`
}

// GetMaxSerialPortsRequest 获取最大串口数量请求
type GetMaxSerialPortsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetMaxSerialPortsResponse 获取最大串口数量响应
type GetMaxSerialPortsResponse struct {
	XMLName xml.Name `xml:"GetMaxSerialPortsResponse"`
	Return  uint32   `xml:"return"`
}

// GetMaxParallelPortsRequest 获取最大并口数量请求
type GetMaxParallelPortsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetMaxParallelPortsResponse 获取最大并口数量响应
type GetMaxParallelPortsResponse struct {
	XMLName xml.Name `xml:"GetMaxParallelPortsResponse"`
	Return  uint32   `xml:"return"`
}

// GetMaxGuestMonitorsRequest 获取最大客户机显示器数量请求
type GetMaxGuestMonitorsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetMaxGuestMonitorsResponse 获取最大客户机显示器数量响应
type GetMaxGuestMonitorsResponse struct {
	XMLName xml.Name `xml:"GetMaxGuestMonitorsResponse"`
	Return  uint32   `xml:"return"`
}

// GetSystemPropertiesInfoRequest 获取系统属性信息请求
type GetSystemPropertiesInfoRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// GetSystemPropertiesInfoResponse 获取系统属性信息响应
type GetSystemPropertiesInfoResponse struct {
	XMLName xml.Name `xml:"GetInfoResponse"`
	Return  string   `xml:"return"`
}
