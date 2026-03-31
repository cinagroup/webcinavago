package soap

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CallSOAP 调用 SOAP 方法（增强版）
func (c *Client) CallSOAP(ctx context.Context, operation string, request interface{}, response interface{}) error {
	// 序列化请求
	reqBody, err := xml.MarshalIndent(request, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 SOAP 请求失败：%w", err)
	}

	// 创建 SOAP 信封
	envelope := &SOAPEEnvelope{
		XMLName: xml.Name{Space: NamespaceSOAP, Local: "Envelope"},
		Xmlns:   NamespaceSOAP,
		Header:  &SOAPHeader{},
		Body: &SOAPBody{
			Content: reqBody,
		},
	}

	// 序列化信封
	xmlData, err := xml.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 SOAP 信封失败：%w", err)
	}

	// 创建 HTTP 请求
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewReader(xmlData))
	if err != nil {
		return fmt.Errorf("创建 HTTP 请求失败：%w", err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	httpReq.Header.Set("SOAPAction", fmt.Sprintf(`"%s"`, operation))

	// 设置基本认证
	if c.username != "" && c.password != "" {
		httpReq.SetBasicAuth(c.username, c.password)
	}

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("HTTP 请求失败：%w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	bodyData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败：%w", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("SOAP 请求失败，状态码：%d, 响应：%s", resp.StatusCode, string(bodyData))
	}

	// 解析 SOAP 响应
	var soapResp SOAPResponse
	if err := xml.Unmarshal(bodyData, &soapResp); err != nil {
		return fmt.Errorf("解析 SOAP 响应失败：%w", err)
	}

	// 检查 SOAP Fault
	if soapResp.Body != nil && soapResp.Body.Fault != nil {
		return fmt.Errorf("SOAP Fault: %s - %s", soapResp.Body.Fault.Code, soapResp.Body.Fault.String)
	}

	// 解析响应数据
	if response != nil {
		if err := xml.Unmarshal(bodyData, response); err != nil {
			return fmt.Errorf("解析响应数据失败：%w", err)
		}
	}

	return nil
}

// SOAPEEnvelope SOAP 信封
type SOAPEEnvelope struct {
	XMLName xml.Name    `xml:"soapenv:Envelope"`
	Xmlns   string      `xml:"xmlns:soapenv,attr"`
	Header  *SOAPHeader `xml:"soapenv:Header"`
	Body    *SOAPBody   `xml:"soapenv:Body"`
}

// SOAPHeader SOAP 头
type SOAPHeader struct {
	XMLName xml.Name `xml:"soapenv:Header"`
}

// SOAPBody SOAP 体
type SOAPBody struct {
	XMLName xml.Name        `xml:"soapenv:Body"`
	Content []byte          `xml:",innerxml"`
	Fault   *SOAPFault      `xml:"soapenv:Fault,omitempty"`
}

// SOAPResponse SOAP 响应
type SOAPResponse struct {
	XMLName xml.Name   `xml:"soapenv:Envelope"`
	Body    *SOAPBody  `xml:"soapenv:Body"`
}

// SOAPFault SOAP 错误
type SOAPFault struct {
	XMLName xml.Name `xml:"soapenv:Fault"`
	Code    string   `xml:"faultcode"`
	String  string   `xml:"faultstring"`
	Detail  string   `xml:"soapenv:Detail,omitempty"`
}

// GetVersion 获取 VirtualBox 版本信息
func (c *Client) GetVersion(ctx context.Context) (version, revision, apiVersion string, err error) {
	// 创建 VirtualBox 对象引用
	vboxRef := ManagedObjectRef{
		Type:  "IVirtualBox",
		Value: "VirtualBox",
	}

	vbox := NewIVirtualBox(c, vboxRef)

	version, err = vbox.GetVersion(ctx)
	if err != nil {
		return "", "", "", err
	}

	revisionNum, err := vbox.GetVersionRev(ctx)
	if err != nil {
		return version, "", "", err
	}
	revision = fmt.Sprintf("r%d", revisionNum)

	apiVersion, err = vbox.GetAPIVersion(ctx)
	if err != nil {
		return version, revision, "", err
	}

	return version, revision, apiVersion, nil
}

// Connect 连接到 VirtualBox
func (c *Client) Connect(ctx context.Context) (*IVirtualBox, error) {
	// 测试连接
	_, _, _, err := c.GetVersion(ctx)
	if err != nil {
		return nil, err
	}

	// 创建 VirtualBox 对象引用
	vboxRef := ManagedObjectRef{
		Type:  "IVirtualBox",
		Value: "VirtualBox",
	}

	return NewIVirtualBox(c, vboxRef), nil
}

// 请求类型（补充）

type GetHostMemorySizeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetMemoryAvailableRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHostProcessorCountRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHostProcessorSpeedRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorOnlineCoreCountRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorDescriptionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorFeatureRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Feature string `xml:"feature"`
}

type GetBootTimeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetLastShutdownTimeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetForegroundProcessRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetForegroundProcessNameRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetNetworkInterfacesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHardDisksRequest2 struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDVDDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetFloppyDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetUSBDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetUSBDeviceFiltersRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type CreateUSBDeviceFilterRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type InsertUSBDeviceFilterRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Position uint32           `xml:"position"`
	Filter   ManagedObjectRef `xml:"filter"`
}

type RemoveUSBDeviceFilterRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Position uint32           `xml:"position"`
}

type UpdateUSBDeviceFiltersRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSerialPortsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetParallelPortsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetAudioInputsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetAudioOutputsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetPCIAddressRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string           `xml:"name"`
}

type GetPCIDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetPCIDevicePlugRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type FindUSBDeviceRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      string           `xml:"id"`
}

type FindUSBDeviceByFiltersRequest struct {
	XMLName      xml.Name
	This         ManagedObjectRef `xml:"_this"`
	VendorId     uint16           `xml:"vendorId"`
	ProductId    uint16           `xml:"productId"`
	Manufacturer string           `xml:"manufacturer"`
	Product      string           `xml:"product"`
	Serial       string           `xml:"serial"`
	Remote       string           `xml:"remote"`
}

type GetPerformanceCollectorRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDHCPServersRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type CreateDHCPServerRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string           `xml:"name"`
}

type RemoveDHCPServerRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Server  ManagedObjectRef `xml:"server"`
}

type GetGraphicsAdaptersRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetGuestAdditionsISORequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetNumaNodesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetNumaNodeMemoryBalloonSizeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	NodeID  uint32           `xml:"nodeID"`
}

type GetVideoCaptureDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetWebCamDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetRawPCIDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetRawPCIDeviceRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string           `xml:"name"`
}

type GetRawPCIDeviceDependentDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string           `xml:"name"`
}

type CanAttachRawPCIDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDetailsRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHypervisorRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHardwareVirtExRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHardwareVirtExSupportedRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetNestedPagingSupportedRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetNestedPagingEnabledRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetLargePagesSupportedRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetLargePagesEnabledRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorUseLargePagesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorHWVirtExSupportedRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorHWVirtExEnabledRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetProcessorHWVirtExActiveRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// 响应类型（补充）

type GetHostMemorySizeResponse struct {
	XMLName xml.Name `xml:"GetMemorySizeResponse"`
	Return  uint64   `xml:"return"`
}

type GetMemoryAvailableResponse struct {
	XMLName xml.Name `xml:"GetMemoryAvailableResponse"`
	Return  uint64   `xml:"return"`
}

type GetHostProcessorCountResponse struct {
	XMLName xml.Name `xml:"GetProcessorCountResponse"`
	Return  uint32   `xml:"return"`
}

type GetHostProcessorSpeedResponse struct {
	XMLName xml.Name `xml:"GetProcessorSpeedResponse"`
	Return  uint32   `xml:"return"`
}

type GetProcessorOnlineCoreCountResponse struct {
	XMLName xml.Name `xml:"GetProcessorOnlineCoreCountResponse"`
	Return  uint32   `xml:"return"`
}

type GetProcessorDescriptionResponse struct {
	XMLName xml.Name `xml:"GetProcessorDescriptionResponse"`
	Return  string   `xml:"return"`
}

type GetProcessorFeatureResponse struct {
	XMLName xml.Name `xml:"GetProcessorFeatureResponse"`
	Return  bool     `xml:"return"`
}

type GetBootTimeResponse struct {
	XMLName xml.Name `xml:"GetBootTimeResponse"`
	Return  int64    `xml:"return"`
}

type GetLastShutdownTimeResponse struct {
	XMLName xml.Name `xml:"GetLastShutdownTimeResponse"`
	Return  int64    `xml:"return"`
}

type GetForegroundProcessResponse struct {
	XMLName xml.Name `xml:"GetForegroundProcessResponse"`
	Return  uint32   `xml:"return"`
}

type GetForegroundProcessNameResponse struct {
	XMLName xml.Name `xml:"GetForegroundProcessNameResponse"`
	Return  string   `xml:"return"`
}

type GetNetworkInterfacesResponse struct {
	XMLName xml.Name             `xml:"GetNetworkInterfacesResponse"`
	Return  []HostNetworkInterface `xml:"return"`
}

type GetHardDisksResponse2 struct {
	XMLName xml.Name             `xml:"GetHardDisksResponse"`
	Return  []HostDiskPartition  `xml:"return"`
}

type GetDVDDevicesResponse struct {
	XMLName xml.Name         `xml:"GetDVDDevicesResponse"`
	Return  []HostDVDDrive   `xml:"return"`
}

type GetFloppyDevicesResponse struct {
	XMLName xml.Name           `xml:"GetFloppyDevicesResponse"`
	Return  []HostFloppyDrive  `xml:"return"`
}

type GetUSBDevicesResponse struct {
	XMLName xml.Name       `xml:"GetUSBDevicesResponse"`
	Return  []USBDevice    `xml:"return"`
}

type GetUSBDeviceFiltersResponse struct {
	XMLName xml.Name         `xml:"GetUSBDeviceFiltersResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

type CreateUSBDeviceFilterResponse struct {
	XMLName xml.Name       `xml:"CreateUSBDeviceFilterResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type InsertUSBDeviceFilterResponse struct {
	XMLName xml.Name `xml:"InsertUSBDeviceFilterResponse"`
}

type RemoveUSBDeviceFilterResponse struct {
	XMLName xml.Name `xml:"RemoveUSBDeviceFilterResponse"`
}

type UpdateUSBDeviceFiltersResponse struct {
	XMLName xml.Name `xml:"UpdateUSBDeviceFiltersResponse"`
}

type GetSerialPortsResponse struct {
	XMLName xml.Name         `xml:"GetSerialPortsResponse"`
	Return  []HostSerialPort `xml:"return"`
}

type GetParallelPortsResponse struct {
	XMLName xml.Name           `xml:"GetParallelPortsResponse"`
	Return  []HostParallelPort `xml:"return"`
}

type GetAudioInputsResponse struct {
	XMLName xml.Name         `xml:"GetAudioInputsResponse"`
	Return  []HostAudioInput `xml:"return"`
}

type GetAudioOutputsResponse struct {
	XMLName xml.Name          `xml:"GetAudioOutputsResponse"`
	Return  []HostAudioOutput `xml:"return"`
}

type GetPCIAddressResponse struct {
	XMLName xml.Name `xml:"GetPCIAddressResponse"`
	Return  string   `xml:"return"`
}

type GetPCIDevicesResponse struct {
	XMLName xml.Name     `xml:"GetPCIDevicesResponse"`
	Return  []PCIDevice  `xml:"return"`
}

type GetPCIDevicePlugResponse struct {
	XMLName xml.Name      `xml:"GetPCIDevicePlugResponse"`
	Return  PCIDevicePlug `xml:"return"`
}

type FindUSBDeviceResponse struct {
	XMLName xml.Name       `xml:"FindUSBDeviceResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type FindUSBDeviceByFiltersResponse struct {
	XMLName xml.Name       `xml:"FindUSBDeviceByFiltersResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetPerformanceCollectorResponse struct {
	XMLName xml.Name       `xml:"GetPerformanceCollectorResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetDHCPServersResponse struct {
	XMLName xml.Name         `xml:"GetDHCPServersResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

type CreateDHCPServerResponse struct {
	XMLName xml.Name       `xml:"CreateDHCPServerResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type RemoveDHCPServerResponse struct {
	XMLName xml.Name `xml:"RemoveDHCPServerResponse"`
}

type GetGraphicsAdaptersResponse struct {
	XMLName xml.Name         `xml:"GetGraphicsAdaptersResponse"`
	Return  []GraphicsAdapter `xml:"return"`
}

type GetGuestAdditionsISOResponse struct {
	XMLName xml.Name `xml:"GetGuestAdditionsISOResponse"`
	Return  string   `xml:"return"`
}

type GetNumaNodesResponse struct {
	XMLName xml.Name       `xml:"GetNumaNodesResponse"`
	Return  []HostNumaNode `xml:"return"`
}

type GetNumaNodeMemoryBalloonSizeResponse struct {
	XMLName xml.Name `xml:"GetNumaNodeMemoryBalloonSizeResponse"`
	Return  uint32   `xml:"return"`
}

type GetVideoCaptureDevicesResponse struct {
	XMLName xml.Name          `xml:"GetVideoCaptureDevicesResponse"`
	Return  []VideoCaptureDevice `xml:"return"`
}

type GetWebCamDevicesResponse struct {
	XMLName xml.Name      `xml:"GetWebCamDevicesResponse"`
	Return  []WebCamDevice `xml:"return"`
}

type GetRawPCIDevicesResponse struct {
	XMLName xml.Name       `xml:"GetRawPCIDevicesResponse"`
	Return  []RawPCIDevice `xml:"return"`
}

type GetRawPCIDeviceResponse struct {
	XMLName xml.Name     `xml:"GetRawPCIDeviceResponse"`
	Return  RawPCIDevice `xml:"return"`
}

type GetRawPCIDeviceDependentDevicesResponse struct {
	XMLName xml.Name `xml:"GetRawPCIDeviceDependentDevicesResponse"`
	Return  []string `xml:"return"`
}

type CanAttachRawPCIDevicesResponse struct {
	XMLName xml.Name `xml:"CanAttachRawPCIDevicesResponse"`
	Return  bool     `xml:"return"`
}

type GetDetailsResponse struct {
	XMLName xml.Name `xml:"GetDetailsResponse"`
	Return  string   `xml:"return"`
}

type GetHypervisorResponse struct {
	XMLName xml.Name `xml:"GetHypervisorResponse"`
	Return  string   `xml:"return"`
}

type GetHardwareVirtExResponse struct {
	XMLName xml.Name `xml:"GetHardwareVirtExResponse"`
	Return  bool     `xml:"return"`
}

type GetHardwareVirtExSupportedResponse struct {
	XMLName xml.Name `xml:"GetHardwareVirtExSupportedResponse"`
	Return  bool     `xml:"return"`
}

type GetNestedPagingSupportedResponse struct {
	XMLName xml.Name `xml:"GetNestedPagingSupportedResponse"`
	Return  bool     `xml:"return"`
}

type GetNestedPagingEnabledResponse struct {
	XMLName xml.Name `xml:"GetNestedPagingEnabledResponse"`
	Return  bool     `xml:"return"`
}

type GetLargePagesSupportedResponse struct {
	XMLName xml.Name `xml:"GetLargePagesSupportedResponse"`
	Return  bool     `xml:"return"`
}

type GetLargePagesEnabledResponse struct {
	XMLName xml.Name `xml:"GetLargePagesEnabledResponse"`
	Return  bool     `xml:"return"`
}

type GetProcessorUseLargePagesResponse struct {
	XMLName xml.Name `xml:"GetProcessorUseLargePagesResponse"`
	Return  bool     `xml:"return"`
}

type GetProcessorHWVirtExSupportedResponse struct {
	XMLName xml.Name `xml:"GetProcessorHWVirtExSupportedResponse"`
	Return  bool     `xml:"return"`
}

type GetProcessorHWVirtExEnabledResponse struct {
	XMLName xml.Name `xml:"GetProcessorHWVirtExEnabledResponse"`
	Return  bool     `xml:"return"`
}

type GetProcessorHWVirtExActiveResponse struct {
	XMLName xml.Name `xml:"GetProcessorHWVirtExActiveResponse"`
	Return  bool     `xml:"return"`
}

// 数据结构类型

// HostNetworkInterface 主机网络接口
type HostNetworkInterface struct {
	XMLName         xml.Name `xml:"HostNetworkInterface"`
	Name            string   `xml:"name"`
	ShortName       string   `xml:"shortName"`
	IPAddress       string   `xml:"IPAddress"`
	NetworkMask     string   `xml:"networkMask"`
	IPV6Address     string   `xml:"IPV6Address"`
	IPV6NetworkMaskPrefixLength int32 `xml:"IPV6NetworkMaskPrefixLength"`
	HardwareAddress string   `xml:"hardwareAddress"`
	MediumType      string   `xml:"mediumType"`
	Status          string   `xml:"status"`
	NetworkType     string   `xml:"networkType"`
	InterNetworkType string  `xml:"interNetworkType"`
	VBoxNetworkName string   `xml:"VBoxNetworkName"`
	Gateway         string   `xml:"gateway"`
	DHCP            bool     `xml:"DHCP"`
	Operational     bool     `xml:"operational"`
}

// HostDiskPartition 主机磁盘分区
type HostDiskPartition struct {
	XMLName     xml.Name `xml:"HostDiskPartition"`
	Path        string   `xml:"path"`
	Filesystem  string   `xml:"filesystem"`
	Size        uint64   `xml:"size"`
	Free        uint64   `xml:"free"`
	Used        uint64   `xml:"used"`
	Usage       uint32   `xml:"usage"` // percentage
	Type        string   `xml:"type"`
	IsHardDisk  bool     `xml:"isHardDisk"`
}

// HostDVDDrive 主机 DVD 驱动器
type HostDVDDrive struct {
	XMLName    xml.Name `xml:"HostDVDDrive"`
	Name       string   `xml:"name"`
	HostDrive  bool     `xml:"hostDrive"`
	DeviceType string   `xml:"deviceType"`
}

// HostFloppyDrive 主机软盘驱动器
type HostFloppyDrive struct {
	XMLName   xml.Name `xml:"HostFloppyDrive"`
	Name      string   `xml:"name"`
	HostDrive bool     `xml:"hostDrive"`
}

// USBDevice USB 设备
type USBDevice struct {
	XMLName     xml.Name `xml:"USBDevice"`
	ID          string   `xml:"id"`
	VendorID    uint16   `xml:"vendorId"`
	ProductID   uint16   `xml:"productId"`
	Revision    uint16   `xml:"revision"`
	Manufacturer string  `xml:"manufacturer"`
	Product     string   `xml:"product"`
	Serial      string   `xml:"serial"`
	Address     string   `xml:"address"`
	Remote      bool     `xml:"remote"`
	State       string   `xml:"state"`
}

// HostSerialPort 主机串口
type HostSerialPort struct {
	XMLName    xml.Name `xml:"HostSerialPort"`
	Name       string   `xml:"name"`
	Path       string   `xml:"path"`
	HostPipe   bool     `xml:"hostPipe"`
}

// HostParallelPort 主机并口
type HostParallelPort struct {
	XMLName xml.Name `xml:"HostParallelPort"`
	Name    string   `xml:"name"`
	Path    string   `xml:"path"`
	IRQ     uint32   `xml:"IRQ"`
	IOBase  uint32   `xml:"IOBase"`
}

// HostAudioInput 主机音频输入
type HostAudioInput struct {
	XMLName xml.Name `xml:"HostAudioInput"`
	Name    string   `xml:"name"`
}

// HostAudioOutput 主机音频输出
type HostAudioOutput struct {
	XMLName xml.Name `xml:"HostAudioOutput"`
	Name    string   `xml:"name"`
}

// PCIDevice PCI 设备
type PCIDevice struct {
	XMLName      xml.Name `xml:"PCIDevice"`
	Name         string   `xml:"name"`
	Domain       uint32   `xml:"domain"`
	Bus          uint32   `xml:"bus"`
	Device       uint32   `xml:"device"`
	Function     uint32   `xml:"function"`
	VendorID     uint16   `xml:"vendorId"`
	DeviceID     uint16   `xml:"deviceId"`
	Revision     uint8    `xml:"revision"`
	ClassCode    uint32   `xml:"classCode"`
	IRQ          uint32   `xml:"IRQ"`
	IOBase       uint64   `xml:"IOBase"`
	IOLimit      uint64   `xml:"IOLimit"`
	MemoryBase   uint64   `xml:"memoryBase"`
	MemoryLimit  uint64   `xml:"memoryLimit"`
	PrefMemoryBase uint64 `xml:"prefMemoryBase"`
	PrefMemoryLimit uint64 `xml:"prefMemoryLimit"`
}

// PCIDevicePlug PCI 设备插拔信息
type PCIDevicePlug struct {
	XMLName          xml.Name `xml:"PCIDevicePlug"`
	PCIDevices       []PCIDevice `xml:"PCIDevices"`
	IOMMUGroups      []IOMMUGroup `xml:"IOMMUGroups"`
	DeviceTree       []DeviceTreeNode `xml:"deviceTree"`
}

// IOMMUGroup IOMMU 组
type IOMMUGroup struct {
	XMLName xml.Name `xml:"IOMMUGroup"`
	ID      uint32   `xml:"id"`
	Devices []string `xml:"devices"`
}

// DeviceTreeNode 设备树节点
type DeviceTreeNode struct {
	XMLName  xml.Name `xml:"DeviceTreeNode"`
	Name     string   `xml:"name"`
	Children []DeviceTreeNode `xml:"children"`
}

// GraphicsAdapter 图形适配器
type GraphicsAdapter struct {
	XMLName     xml.Name `xml:"GraphicsAdapter"`
	PCIBus      uint32   `xml:"PCIBus"`
	PCIDevice   uint32   `xml:"PCIDevice"`
	PCIFunction uint32   `xml:"PCIFunction"`
	VendorID    uint16   `xml:"vendorId"`
	DeviceID    uint16   `xml:"deviceId"`
	Revision    uint8    `xml:"revision"`
	Name        string   `xml:"name"`
	Chipset     string   `xml:"chipset"`
	VRAM        uint64   `xml:"vRAM"`
	Attached    bool     `xml:"attached"`
}

// HostNumaNode NUMA 节点
type HostNumaNode struct {
	XMLName       xml.Name `xml:"HostNumaNode"`
	NodeID        uint32   `xml:"nodeID"`
	MemorySize    uint64   `xml:"memorySize"`
	MemoryFree    uint64   `xml:"memoryFree"`
	CPUs          []uint32 `xml:"CPUs"`
}

// VideoCaptureDevice 视频捕捉设备
type VideoCaptureDevice struct {
	XMLName xml.Name `xml:"VideoCaptureDevice"`
	Name    string   `xml:"name"`
	Path    string   `xml:"path"`
}

// WebCamDevice 网络摄像头设备
type WebCamDevice struct {
	XMLName xml.Name `xml:"WebCamDevice"`
	Name    string   `xml:"name"`
	Path    string   `xml:"path"`
}

// RawPCIDevice 原始 PCI 设备
type RawPCIDevice struct {
	XMLName  xml.Name `xml:"RawPCIDevice"`
	Name     string   `xml:"name"`
	Domain   uint32   `xml:"domain"`
	Bus      uint32   `xml:"bus"`
	Device   uint32   `xml:"device"`
	Function uint32   `xml:"function"`
}

// IHostUSBDeviceFilter 主机 USB 设备过滤器
type IHostUSBDeviceFilter struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIHostUSBDeviceFilter 创建 IHostUSBDeviceFilter 实例
func NewIHostUSBDeviceFilter(client *Client, ref ManagedObjectRef) *IHostUSBDeviceFilter {
	return &IHostUSBDeviceFilter{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (f *IHostUSBDeviceFilter) GetRef() ManagedObjectRef {
	return f.ref
}

// IUSBDevice USB 设备对象
type IUSBDevice struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIUSBDevice 创建 IUSBDevice 实例
func NewIUSBDevice(client *Client, ref ManagedObjectRef) *IUSBDevice {
	return &IUSBDevice{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (d *IUSBDevice) GetRef() ManagedObjectRef {
	return d.ref
}

// IPerformanceCollector 性能收集器
type IPerformanceCollector struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIPerformanceCollector 创建 IPerformanceCollector 实例
func NewIPerformanceCollector(client *Client, ref ManagedObjectRef) *IPerformanceCollector {
	return &IPerformanceCollector{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (c *IPerformanceCollector) GetRef() ManagedObjectRef {
	return c.ref
}

// IDHCPServer DHCP 服务器
type IDHCPServer struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIDHCPServer 创建 IDHCPServer 实例
func NewIDHCPServer(client *Client, ref ManagedObjectRef) *IDHCPServer {
	return &IDHCPServer{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (s *IDHCPServer) GetRef() ManagedObjectRef {
	return s.ref
}
