package mysql

type clientTelemetry struct {
	ID     int64  `gorm:"column:id;primary_key"`
	UserID int64  `gorm:"column:user_id"`
	TabID  string `gorm:"column:tab_id"`

	AppVersion      string `gorm:"column:app_version"`
	Route           string `gorm:"column:route"`
	VisibilityState string `gorm:"column:visibility_state"`
	UptimeMillis    int    `gorm:"column:uptime_millis"`
	DomNodes        int    `gorm:"column:dom_nodes"`
	ComponentCount  int    `gorm:"column:component_count"`
	JSErrorCount    int    `gorm:"column:js_error_count"`

	UsedHeapBytes   int64  `gorm:"column:used_heap_bytes"`
	TotalHeapBytes  int64  `gorm:"column:total_heap_bytes"`
	LongTaskCount   int    `gorm:"column:long_task_count"`
	LongTaskTotalMs int    `gorm:"column:long_task_total_ms"`
	CPUPressure     string `gorm:"column:cpu_pressure"`

	Platform         string  `gorm:"column:platform"`
	PlatformVersion  string  `gorm:"column:platform_version"`
	Arch             string  `gorm:"column:arch"`
	CPUCores         int16   `gorm:"column:cpu_cores"`
	RAMGB            float32 `gorm:"column:ram_gb"`
	GPUVendor        string  `gorm:"column:gpu_vendor"`
	GPURenderer      string  `gorm:"column:gpu_renderer"`
	ScreenWidth      int16   `gorm:"column:screen_width"`
	ScreenHeight     int16   `gorm:"column:screen_height"`
	DevicePixelRatio float32 `gorm:"column:device_pixel_ratio"`
	MaxTouchPoints   int16   `gorm:"column:max_touch_points"`
	IsMobile         bool    `gorm:"column:is_mobile"`
	IsWebdriver      bool    `gorm:"column:is_webdriver"`

	NetEffectiveType string  `gorm:"column:net_effective_type"`
	NetRTTMs         int     `gorm:"column:net_rttms"`
	NetDownlinkMbps  float32 `gorm:"column:net_downlink_mbps"`
	SaveData         bool    `gorm:"column:save_data"`
	BrowserLang      string  `gorm:"column:browser_lang"`
	Timezone         string  `gorm:"column:timezone"`
	UserAgent        string  `gorm:"column:user_agent"`

	CreatedAt int64 `gorm:"column:created_at"`
}

func (*clientTelemetry) TableName() string {
	return "client_telemetry"
}
