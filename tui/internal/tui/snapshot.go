package tui

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

// Snapshot holds the latest daemon state. Screens render from this value.
//
// Refresh runs in a background goroutine and mutates this value in place while
// the main loop reads it for rendering; mu serialises those accesses.
type Snapshot struct {
	mu      sync.Mutex
	Healthy bool
	Error   string
	// Failures tracks consecutive per-method failures for the degraded banner.
	Failures map[string]int
	// Errors keeps the last raw failure message per method for per-screen display.
	Errors map[string]string

	// Fast fields (fan/status cadence).
	DeviceName           string
	HasAquaris           bool
	IsX11                int32
	TuxedoWmiAvailable   bool
	FanHwmonAvailable    bool
	TccdVersion          string
	FanData              models.FanData
	WebcamSWAvailable    bool
	WebcamSWStatus       bool
	ForceYUV420Avail     bool
	IGpuInfo             models.IGpuInfo
	DGpuInfo             models.DGpuInfo
	IGpuAvailable        int32
	DGpuAvailable        int32
	PrimeState           string
	CPUPower             models.CpuPower
	SensorDataStatus     bool
	DGpuD0Metrics        bool
	FnLockSupported      bool
	FnLockStatus         bool
	NvidiaDefLimit       int32
	NvidiaMaxLimit       int32
	NvidiaAvailable      bool
	UnsupportedTGP       bool
	FanMinSpeed          int32
	FansOffAvailable     bool
	ChargeStartThreshold int32
	ChargeEndThreshold   int32
	ChargeType           models.ChargeType

	// Slow fields (profiles/settings cadence).
	ActiveProfile           models.Profile
	CustomProfiles          []models.Profile
	DefaultProfiles         []models.Profile
	Profiles                []models.Profile
	DefaultValuesProfile    models.Profile
	DisplayModes            []models.DisplayFreqRes
	ODMPowerLimits          []models.TDPInfo
	Settings                models.Settings
	ODMProfilesAvailable    []string
	KeyboardCaps            models.KeyboardCapabilities
	LightbarCaps            models.LightbarCapabilities
	KeyboardStates          []models.KeyboardState
	LightbarStates          *models.LightbarState
	ChargingProfiles        []string
	CurrentChargingProfile  string
	ChargingPriorities      []string
	CurrentChargingPriority string
	ChargeStartAvailable    []int32
	ChargeEndAvailable      []int32
}

// ok clears the consecutive-failure counter and stored error for a method.
func (s *Snapshot) ok(method string) {
	if s.Failures != nil {
		delete(s.Failures, method)
	}
	if s.Errors != nil {
		delete(s.Errors, method)
	}
}

// fail increments the consecutive-failure counter for a method.
func (s *Snapshot) fail(method string) {
	if s.Failures == nil {
		s.Failures = map[string]int{}
	}
	s.Failures[method]++
}

// failErr increments the failure counter and records the raw error message so
// the relevant screen can surface it.
func (s *Snapshot) failErr(method string, err error) {
	s.fail(method)
	if s.Errors == nil {
		s.Errors = map[string]string{}
	}
	s.Errors[method] = err.Error()
}

func (s *Snapshot) fetchFast(c *dbus.Client) {
	if v, err := c.GetString("GetDeviceName"); err == nil {
		s.DeviceName = v
		s.ok("GetDeviceName")
	} else {
		s.failErr("GetDeviceName", err)
	}
	if v, err := c.GetBool("DeviceHasAquaris"); err == nil {
		s.HasAquaris = v
		s.ok("DeviceHasAquaris")
	} else {
		s.failErr("DeviceHasAquaris", err)
	}
	if v, err := c.GetInt("GetIsX11"); err == nil {
		s.IsX11 = v
		s.ok("GetIsX11")
	} else {
		s.failErr("GetIsX11", err)
	}
	if v, err := c.GetBool("TuxedoWmiAvailable"); err == nil {
		s.TuxedoWmiAvailable = v
		s.ok("TuxedoWmiAvailable")
	} else {
		s.failErr("TuxedoWmiAvailable", err)
	}
	if v, err := c.GetBool("FanHwmonAvailable"); err == nil {
		s.FanHwmonAvailable = v
		s.ok("FanHwmonAvailable")
	} else {
		s.failErr("FanHwmonAvailable", err)
	}
	if v, err := c.GetString("TccdVersion"); err == nil {
		s.TccdVersion = v
		s.ok("TccdVersion")
	} else {
		s.failErr("TccdVersion", err)
	}
	if err := c.GetJSON("GetFanDataJSON", &s.FanData); err == nil {
		s.ok("GetFanDataJSON")
	} else {
		s.failErr("GetFanDataJSON", err)
	}
	if v, err := c.GetBool("WebcamSWAvailable"); err == nil {
		s.WebcamSWAvailable = v
		s.ok("WebcamSWAvailable")
	} else {
		s.failErr("WebcamSWAvailable", err)
	}
	if v, err := c.GetBool("GetWebcamSWStatus"); err == nil {
		s.WebcamSWStatus = v
		s.ok("GetWebcamSWStatus")
	} else {
		s.failErr("GetWebcamSWStatus", err)
	}
	if v, err := c.GetBool("GetForceYUV420OutputSwitchAvailable"); err == nil {
		s.ForceYUV420Avail = v
		s.ok("GetForceYUV420OutputSwitchAvailable")
	} else {
		s.failErr("GetForceYUV420OutputSwitchAvailable", err)
	}
	var iGpu models.IGpuInfo
	if err := c.GetJSON("GetIGpuInfoValuesJSON", &iGpu); err == nil {
		s.IGpuInfo = iGpu
		s.ok("GetIGpuInfoValuesJSON")
	} else {
		s.failErr("GetIGpuInfoValuesJSON", err)
	}
	var dGpu models.DGpuInfo
	if err := c.GetJSON("GetDGpuInfoValuesJSON", &dGpu); err == nil {
		s.DGpuInfo = dGpu
		s.ok("GetDGpuInfoValuesJSON")
	} else {
		s.failErr("GetDGpuInfoValuesJSON", err)
	}
	if v, err := c.GetInt("GetIGpuAvailable"); err == nil {
		s.IGpuAvailable = v
		s.ok("GetIGpuAvailable")
	} else {
		s.failErr("GetIGpuAvailable", err)
	}
	if v, err := c.GetInt("GetDGpuAvailable"); err == nil {
		s.DGpuAvailable = v
		s.ok("GetDGpuAvailable")
	} else {
		s.failErr("GetDGpuAvailable", err)
	}
	if v, err := c.GetString("GetPrimeState"); err == nil {
		s.PrimeState = v
		s.ok("GetPrimeState")
	} else {
		s.failErr("GetPrimeState", err)
	}
	var cpu models.CpuPower
	if err := c.GetJSON("GetCpuPowerValuesJSON", &cpu); err == nil {
		s.CPUPower = cpu
		s.ok("GetCpuPowerValuesJSON")
	} else {
		s.failErr("GetCpuPowerValuesJSON", err)
	}
	if v, err := c.GetBool("GetSensorDataCollectionStatus"); err == nil {
		s.SensorDataStatus = v
		s.ok("GetSensorDataCollectionStatus")
	} else {
		s.failErr("GetSensorDataCollectionStatus", err)
	}
	if v, err := c.GetBool("GetDGpuD0Metrics"); err == nil {
		s.DGpuD0Metrics = v
		s.ok("GetDGpuD0Metrics")
	} else {
		s.failErr("GetDGpuD0Metrics", err)
	}
	if v, err := c.GetBool("GetFnLockSupported"); err == nil {
		s.FnLockSupported = v
		s.ok("GetFnLockSupported")
	} else {
		s.failErr("GetFnLockSupported", err)
	}
	if s.FnLockSupported {
		if v, err := c.GetBool("GetFnLockStatus"); err == nil {
			s.FnLockStatus = v
			s.ok("GetFnLockStatus")
		} else {
			s.failErr("GetFnLockStatus", err)
		}
	}
	if v, err := c.GetInt("GetNVIDIAPowerCTRLDefaultPowerLimit"); err == nil {
		s.NvidiaDefLimit = v
		s.ok("GetNVIDIAPowerCTRLDefaultPowerLimit")
	} else {
		s.failErr("GetNVIDIAPowerCTRLDefaultPowerLimit", err)
	}
	if v, err := c.GetInt("GetNVIDIAPowerCTRLMaxPowerLimit"); err == nil {
		s.NvidiaMaxLimit = v
		s.ok("GetNVIDIAPowerCTRLMaxPowerLimit")
	} else {
		s.failErr("GetNVIDIAPowerCTRLMaxPowerLimit", err)
	}
	if v, err := c.GetBool("GetNVIDIAPowerCTRLAvailable"); err == nil {
		s.NvidiaAvailable = v
		s.ok("GetNVIDIAPowerCTRLAvailable")
	} else {
		s.failErr("GetNVIDIAPowerCTRLAvailable", err)
	}
	if v, err := c.GetBool("GetIsUnsupportedConfigurableTGPDevice"); err == nil {
		s.UnsupportedTGP = v
		s.ok("GetIsUnsupportedConfigurableTGPDevice")
	} else {
		s.failErr("GetIsUnsupportedConfigurableTGPDevice", err)
	}
	if v, err := c.GetInt("GetFansMinSpeed"); err == nil {
		s.FanMinSpeed = v
		s.ok("GetFansMinSpeed")
	} else {
		s.failErr("GetFansMinSpeed", err)
	}
	if v, err := c.GetBool("GetFansOffAvailable"); err == nil {
		s.FansOffAvailable = v
		s.ok("GetFansOffAvailable")
	} else {
		s.failErr("GetFansOffAvailable", err)
	}
	if v, err := c.GetInt("GetChargeStartThreshold"); err == nil {
		s.ChargeStartThreshold = v
		s.ok("GetChargeStartThreshold")
	} else {
		s.failErr("GetChargeStartThreshold", err)
	}
	if v, err := c.GetInt("GetChargeEndThreshold"); err == nil {
		s.ChargeEndThreshold = v
		s.ok("GetChargeEndThreshold")
	} else {
		s.failErr("GetChargeEndThreshold", err)
	}
	if v, err := c.GetString("GetChargeType"); err == nil {
		s.ChargeType = models.ChargeType(v)
		s.ok("GetChargeType")
	} else {
		s.failErr("GetChargeType", err)
	}
}

func (s *Snapshot) fetchSlow(c *dbus.Client) {
	var active models.Profile
	if err := c.GetJSON("GetActiveProfileJSON", &active); err == nil {
		s.ActiveProfile = active
		s.ok("GetActiveProfileJSON")
	} else {
		s.failErr("GetActiveProfileJSON", err)
	}
	var custom []models.Profile
	if err := c.GetJSON("GetCustomProfilesJSON", &custom); err == nil {
		s.CustomProfiles = custom
		s.ok("GetCustomProfilesJSON")
	} else {
		s.failErr("GetCustomProfilesJSON", err)
	}
	var defaults []models.Profile
	if err := c.GetJSON("GetDefaultProfilesJSON", &defaults); err == nil {
		s.DefaultProfiles = defaults
		s.ok("GetDefaultProfilesJSON")
	} else {
		s.failErr("GetDefaultProfilesJSON", err)
	}
	var profiles []models.Profile
	if err := c.GetJSON("GetProfilesJSON", &profiles); err == nil {
		s.Profiles = profiles
		s.ok("GetProfilesJSON")
	} else {
		s.failErr("GetProfilesJSON", err)
	}
	var defVals models.Profile
	if err := c.GetJSON("GetDefaultValuesProfileJSON", &defVals); err == nil {
		s.DefaultValuesProfile = defVals
		s.ok("GetDefaultValuesProfileJSON")
	} else {
		s.failErr("GetDefaultValuesProfileJSON", err)
	}
	var modes []models.DisplayFreqRes
	if err := c.GetJSON("GetDisplayModesJSON", &modes); err == nil {
		s.DisplayModes = modes
		s.ok("GetDisplayModesJSON")
	} else {
		s.failErr("GetDisplayModesJSON", err)
	}
	var tdp []models.TDPInfo
	if err := c.GetJSON("ODMPowerLimitsJSON", &tdp); err == nil {
		s.ODMPowerLimits = tdp
		s.ok("ODMPowerLimitsJSON")
	} else {
		s.failErr("ODMPowerLimitsJSON", err)
	}
	var settings models.Settings
	if err := c.GetJSON("GetSettingsJSON", &settings); err == nil {
		s.Settings = settings
		s.ok("GetSettingsJSON")
	} else {
		s.failErr("GetSettingsJSON", err)
	}
	if v, err := c.GetStringSlice("ODMProfilesAvailable"); err == nil {
		s.ODMProfilesAvailable = v
		s.ok("ODMProfilesAvailable")
	} else {
		s.failErr("ODMProfilesAvailable", err)
	}
	var kbCaps models.KeyboardCapabilities
	if err := c.GetJSON("GetKeyboardCapabilitiesJSON", &kbCaps); err == nil {
		s.KeyboardCaps = kbCaps
		s.ok("GetKeyboardCapabilitiesJSON")
	} else {
		s.failErr("GetKeyboardCapabilitiesJSON", err)
	}
	var lbCaps models.LightbarCapabilities
	if err := c.GetJSON("GetLightbarCapabilitiesJSON", &lbCaps); err == nil {
		s.LightbarCaps = lbCaps
		s.ok("GetLightbarCapabilitiesJSON")
	} else {
		s.failErr("GetLightbarCapabilitiesJSON", err)
	}
	var kbStates []models.KeyboardState
	if err := c.GetJSON("GetKeyboardStatesJSON", &kbStates); err == nil {
		s.KeyboardStates = kbStates
		s.ok("GetKeyboardStatesJSON")
	} else {
		s.failErr("GetKeyboardStatesJSON", err)
	}
	// Lightbar: the daemon may return "{}", "null", or "" when there is no
	// lightbar state; treat those as nil rather than a phantom zero state.
	if raw, err := c.GetString("GetLightbarStatesJSON"); err != nil {
		s.failErr("GetLightbarStatesJSON", err)
	} else {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || trimmed == "null" || trimmed == "{}" {
			s.LightbarStates = nil
			s.ok("GetLightbarStatesJSON")
		} else {
			var lb models.LightbarState
			if err := json.Unmarshal([]byte(trimmed), &lb); err != nil {
				s.failErr("GetLightbarStatesJSON", err)
			} else {
				s.LightbarStates = &lb
				s.ok("GetLightbarStatesJSON")
			}
		}
	}
	if v, err := c.GetString("GetChargingProfilesAvailable"); err == nil {
		profiles, parseErr := parseStringArray(v)
		if parseErr != nil {
			s.failErr("GetChargingProfilesAvailable", parseErr)
		} else {
			s.ChargingProfiles = profiles
			s.ok("GetChargingProfilesAvailable")
		}
	} else {
		s.failErr("GetChargingProfilesAvailable", err)
	}
	if v, err := c.GetString("GetCurrentChargingProfile"); err == nil {
		s.CurrentChargingProfile = v
		s.ok("GetCurrentChargingProfile")
	} else {
		s.failErr("GetCurrentChargingProfile", err)
	}
	if v, err := c.GetString("GetChargingPrioritiesAvailable"); err == nil {
		priorities, parseErr := parseStringArray(v)
		if parseErr != nil {
			s.failErr("GetChargingPrioritiesAvailable", parseErr)
		} else {
			s.ChargingPriorities = priorities
			s.ok("GetChargingPrioritiesAvailable")
		}
	} else {
		s.failErr("GetChargingPrioritiesAvailable", err)
	}
	if v, err := c.GetString("GetCurrentChargingPriority"); err == nil {
		s.CurrentChargingPriority = v
		s.ok("GetCurrentChargingPriority")
	} else {
		s.failErr("GetCurrentChargingPriority", err)
	}
	var start []int32
	if err := c.GetJSON("GetChargeStartAvailableThresholds", &start); err == nil {
		s.ChargeStartAvailable = start
		s.ok("GetChargeStartAvailableThresholds")
	} else {
		s.failErr("GetChargeStartAvailableThresholds", err)
	}
	var end []int32
	if err := c.GetJSON("GetChargeEndAvailableThresholds", &end); err == nil {
		s.ChargeEndAvailable = end
		s.ok("GetChargeEndAvailableThresholds")
	} else {
		s.failErr("GetChargeEndAvailableThresholds", err)
	}
}

func parseStringArray(raw string) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err != nil {
		return nil, err
	}
	return arr, nil
}

// Refresh fetches daemon state into s. slow chooses the profile/settings
// cadence over the fast fan/status cadence. It serialises access to s with mu.
func Refresh(c *dbus.Client, s *Snapshot, slow bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		if r := recover(); r != nil {
			s.Healthy = false
			s.Error = fmt.Sprintf("refresh panic: %v", r)
		}
	}()
	if slow {
		s.fetchSlow(c)
	} else {
		s.fetchFast(c)
	}
	if v, err := c.GetBool("dbusAvailable"); err == nil && !v {
		s.Healthy = false
		s.Error = "daemon unavailable"
		return fmt.Errorf("daemon unavailable")
	} else if err != nil {
		s.Healthy = false
		s.Error = err.Error()
		return err
	}
	s.Healthy = true
	s.Error = ""
	return nil
}
