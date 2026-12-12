package tui

import (
	"encoding/json"
	"fmt"

	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

// Snapshot holds the latest daemon state. Screens render from this value.
type Snapshot struct {
	Healthy bool
	Error   string
	// Failures tracks consecutive per-method failures for the degraded banner.
	Failures map[string]int

	// Fast fields (fan/status cadence).
	DeviceName         string
	HasAquaris         bool
	IsX11             int32
	TuxedoWmiAvailable bool
	FanHwmonAvailable  bool
	TccdVersion        string
	FanData            models.FanData
	WebcamSWAvailable  bool
	WebcamSWStatus     bool
	ForceYUV420Avail   bool
	IIGpuInfo          models.IGpuInfo
	DGpuInfo           models.DGpuInfo
	IIGpuAvailable     int32
	DGpuAvailable      int32
	PrimeState         string
	CpuPower           models.CpuPower
	SensorDataStatus   bool
	D0MetricsUsage     bool
	FnLockSupported    bool
	FnLockStatus       bool
	DGpuD0Metrics      bool
	NvidiaDefLimit     int32
	NvidiaMaxLimit     int32
	NvidiaAvailable    bool
	UnsupportedTGP     bool
	FanMinSpeed        int32
	FansOffAvailable   bool
	WebcamSWStatusStr  string

	// Slow fields (profiles/settings cadence).
	ActiveProfile      models.Profile
	ActiveProfileRaw   string
	Profiles           []models.Profile
	CustomProfiles     []models.Profile
	DefaultProfiles    []models.Profile
	DefaultValuesPro   models.Profile
	Settings           models.Settings
	ODMProfilesAvail  []string
	ODMPowerLimitsJSON string
	KeyboardCaps       models.KeyboardCapabilities
	LightbarCaps       models.LightbarCapabilities
	KeyboardStates     []models.KeyboardState
	LightbarStates     *models.LightbarState
	ChargingProfiles   []string
	CurrentChargingProf string
	ChargingPriorities []string
	CurrentChargingPrio string
	ChargeStartThreshold int32
	ChargeEndThreshold   int32
	ChargeStartAvailable []int32
	ChargeEndAvailable   []int32
	ChargeType           models.ChargeType
	Profiles                []models.Profile
}

// ok clears the consecutive-failure counter for a method that just succeeded.
func (s *Snapshot) ok(method string) {
	if s.Failures != nil {
		delete(s.Failures, method)
	}
}

// fail increments the consecutive-failure counter for a method.
func (s *Snapshot) fail(method string) {
	if s.Failures == nil {
		s.Failures = map[string]int{}
	}
	s.Failures[method]++
}

// fetchOne runs a fast/scalar fetch, recording errors but never failing the whole refresh.
func (s *Snapshot) fetchFast(c *dbus.Client) {
	if v, err := c.GetString("GetDeviceName"); err == nil {
		s.DeviceName = v
		s.ok("GetDeviceName")
	} else {
		s.fail("GetDeviceName")
	}
	if v, err := c.GetBool("DeviceHasAquaris"); err == nil {
		s.HasAquaris = v
		s.ok("DeviceHasAquaris")
	} else {
		s.fail("DeviceHasAquaris")
	}
	if v, err := c.GetInt("GetIsX11"); err == nil {
		s.IsX11 = v
		s.ok("GetIsX11")
	} else {
		s.fail("GetIsX11")
	}
	if v, err := c.GetBool("TuxedoWmiAvailable"); err == nil {
		s.TuxedoWmiAvailable = v
		s.ok("TuxedoWmiAvailable")
	} else {
		s.fail("TuxedoWmiAvailable")
	}
	if v, err := c.GetBool("FanHwmonAvailable"); err == nil {
		s.FanHwmonAvailable = v
		s.ok("FanHwmonAvailable")
	} else {
		s.fail("FanHwmonAvailable")
	}
	if v, err := c.GetString("TccdVersion"); err == nil {
		s.TccdVersion = v
		s.ok("TccdVersion")
	} else {
		s.fail("TccdVersion")
	}
	if err := c.GetJSON("GetFanDataJSON", &s.FanData); err == nil {
		// ok
		s.ok("GetFanDataJSON")
	} else {
		s.fail("GetFanDataJSON")
	}
	if v, err := c.GetBool("WebcamSWAvailable"); err == nil {
		s.WebcamSWAvailable = v
		s.ok("WebcamSWAvailable")
	} else {
		s.fail("WebcamSWAvailable")
	}
	if v, err := c.GetBool("GetWebcamSWStatus"); err == nil {
		s.WebcamSWStatus = v
		s.ok("GetWebcamSWStatus")
	} else {
		s.fail("GetWebcamSWStatus")
	}
	if v, err := c.GetBool("GetForceYUV420OutputSwitchAvailable"); err == nil {
		s.ForceYUV420Avail = v
		s.ok("GetForceYUV420OutputSwitchAvailable")
	} else {
		s.fail("GetForceYUV420OutputSwitchAvailable")
	}
	var iGpu models.IGpuInfo
	if err := c.GetJSON("GetIGpuInfoValuesJSON", &iGpu); err == nil {
		s.IIGpuInfo = iGpu
		s.ok("GetIGpuInfoValuesJSON")
	} else {
		s.fail("GetIGpuInfoValuesJSON")
	}
	var dGpu models.DGpuInfo
	if err := c.GetJSON("GetDGpuInfoValuesJSON", &dGpu); err == nil {
		s.DGpuInfo = dGpu
		s.ok("GetDGpuInfoValuesJSON")
	} else {
		s.fail("GetDGpuInfoValuesJSON")
	}
	if v, err := c.GetInt("GetIGpuAvailable"); err == nil {
		s.IIGpuAvailable = v
		s.ok("GetIGpuAvailable")
	} else {
		s.fail("GetIGpuAvailable")
	}
	if v, err := c.GetInt("GetDGpuAvailable"); err == nil {
		s.DGpuAvailable = v
		s.ok("GetDGpuAvailable")
	} else {
		s.fail("GetDGpuAvailable")
	}
	if v, err := c.GetString("GetPrimeState"); err == nil {
		s.PrimeState = v
		s.ok("GetPrimeState")
	} else {
		s.fail("GetPrimeState")
	}
	var cpu models.CpuPower
	if err := c.GetJSON("GetCpuPowerValuesJSON", &cpu); err == nil {
		s.CpuPower = cpu
		s.ok("GetCpuPowerValuesJSON")
	} else {
		s.fail("GetCpuPowerValuesJSON")
	}
	if v, err := c.GetBool("GetSensorDataCollectionStatus"); err == nil {
		s.SensorDataStatus = v
		s.ok("GetSensorDataCollectionStatus")
	} else {
		s.fail("GetSensorDataCollectionStatus")
	}
	if v, err := c.GetBool("GetDGpuD0Metrics"); err == nil {
		s.DGpuD0Metrics = v
		s.ok("GetDGpuD0Metrics")
	} else {
		s.fail("GetDGpuD0Metrics")
	}
	if v, err := c.GetBool("GetFnLockSupported"); err == nil {
		s.FnLockSupported = v
		s.ok("GetFnLockSupported")
	} else {
		s.fail("GetFnLockSupported")
	}
	if s.FnLockSupported {
		if v, err := c.GetBool("GetFnLockStatus"); err == nil {
			s.FnLockStatus = v
			s.ok("GetFnLockStatus")
		} else {
			s.fail("GetFnLockStatus")
		}
	}
	if v, err := c.GetInt("GetNVIDIAPowerCTRLDefaultPowerLimit"); err == nil {
		s.NvidiaDefLimit = v
		s.ok("GetNVIDIAPowerCTRLDefaultPowerLimit")
	} else {
		s.fail("GetNVIDIAPowerCTRLDefaultPowerLimit")
	}
	if v, err := c.GetInt("GetNVIDIAPowerCTRLMaxPowerLimit"); err == nil {
		s.NvidiaMaxLimit = v
		s.ok("GetNVIDIAPowerCTRLMaxPowerLimit")
	} else {
		s.fail("GetNVIDIAPowerCTRLMaxPowerLimit")
	}
	if v, err := c.GetBool("GetNVIDIAPowerCTRLAvailable"); err == nil {
		s.NvidiaAvailable = v
		s.ok("GetNVIDIAPowerCTRLAvailable")
	} else {
		s.fail("GetNVIDIAPowerCTRLAvailable")
	}
	if v, err := c.GetBool("GetIsUnsupportedConfigurableTGPDevice"); err == nil {
		s.UnsupportedTGP = v
		s.ok("GetIsUnsupportedConfigurableTGPDevice")
	} else {
		s.fail("GetIsUnsupportedConfigurableTGPDevice")
	}
	if v, err := c.GetInt("GetFansMinSpeed"); err == nil {
		s.FanMinSpeed = v
		s.ok("GetFansMinSpeed")
	} else {
		s.fail("GetFansMinSpeed")
	}
	if v, err := c.GetBool("GetFansOffAvailable"); err == nil {
		s.FansOffAvailable = v
		s.ok("GetFansOffAvailable")
	} else {
		s.fail("GetFansOffAvailable")
	}
	if v, err := c.GetInt("GetChargeStartThreshold"); err == nil {
		s.ChargeStartThreshold = v
		s.ok("GetChargeStartThreshold")
	} else {
		s.fail("GetChargeStartThreshold")
	}
	if v, err := c.GetInt("GetChargeEndThreshold"); err == nil {
		s.ChargeEndThreshold = v
		s.ok("GetChargeEndThreshold")
	} else {
		s.fail("GetChargeEndThreshold")
	}
	if v, err := c.GetString("GetChargeType"); err == nil {
		s.ChargeType = models.ChargeType(v)
		s.ok("GetChargeType")
	} else {
		s.fail("GetChargeType")
	}
}

func (s *Snapshot) fetchSlow(c *dbus.Client) {
	var active models.Profile
	if err := c.GetJSON("GetActiveProfileJSON", &active); err == nil {
		s.ActiveProfile = active
		s.ok("GetActiveProfileJSON")
	} else {
		s.fail("GetActiveProfileJSON")
	}
	// Raw active profile JSON kept for the detail view.
	if v, err := c.GetString("GetActiveProfileJSON"); err == nil {
		s.ActiveProfileRaw = v
		s.ok("GetActiveProfileJSON")
	} else {
		s.fail("GetActiveProfileJSON")
	}
	var profiles []models.Profile
	if err := c.GetJSON("GetProfilesJSON", &profiles); err == nil {
		s.Profiles = profiles
		s.ok("GetProfilesJSON")
	} else {
		s.fail("GetProfilesJSON")
	}
	var custom []models.Profile
	if err := c.GetJSON("GetCustomProfilesJSON", &custom); err == nil {
		s.CustomProfiles = custom
		s.ok("GetCustomProfilesJSON")
	} else {
		s.fail("GetCustomProfilesJSON")
	}
	var defaults []models.Profile
	if err := c.GetJSON("GetDefaultProfilesJSON", &defaults); err == nil {
		s.DefaultProfiles = defaults
		s.ok("GetDefaultProfilesJSON")
	} else {
		s.fail("GetDefaultProfilesJSON")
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
		s.DefaultValuesPro = defVals
		s.ok("GetDefaultValuesProfileJSON")
	} else {
		s.fail("GetDefaultValuesProfileJSON")
	}
	var settings models.Settings
	if err := c.GetJSON("GetSettingsJSON", &settings); err == nil {
		s.Settings = settings
		s.ok("GetSettingsJSON")
	} else {
		s.fail("GetSettingsJSON")
	}
	if v, err := c.GetStringSlice("ODMProfilesAvailable"); err == nil {
		s.ODMProfilesAvail = v
		s.ok("ODMProfilesAvailable")
	} else {
		s.fail("ODMProfilesAvailable")
	}
	if v, err := c.GetString("ODMPowerLimitsJSON"); err == nil {
		s.ODMPowerLimitsJSON = v
		s.ok("ODMPowerLimitsJSON")
	} else {
		s.fail("ODMPowerLimitsJSON")
	}
	var kbCaps models.KeyboardCapabilities
	if err := c.GetJSON("GetKeyboardCapabilitiesJSON", &kbCaps); err == nil {
		s.KeyboardCaps = kbCaps
		s.ok("GetKeyboardCapabilitiesJSON")
	} else {
		s.fail("GetKeyboardCapabilitiesJSON")
	}
	var lbCaps models.LightbarCapabilities
	if err := c.GetJSON("GetLightbarCapabilitiesJSON", &lbCaps); err == nil {
		s.LightbarCaps = lbCaps
		s.ok("GetLightbarCapabilitiesJSON")
	} else {
		s.fail("GetLightbarCapabilitiesJSON")
	}
	var kbStates []models.KeyboardState
	if err := c.GetJSON("GetKeyboardStatesJSON", &kbStates); err == nil {
		s.KeyboardStates = kbStates
		s.ok("GetKeyboardStatesJSON")
	} else {
		s.fail("GetKeyboardStatesJSON")
	}
	var lbStates models.LightbarState
	if err := c.GetJSON("GetLightbarStatesJSON", &lbStates); err == nil {
		s.LightbarStates = &lbStates
		s.ok("GetLightbarStatesJSON")
	} else {
		s.fail("GetLightbarStatesJSON")
	}
	if v, err := c.GetString("GetChargingProfilesAvailable"); err == nil {
		s.ChargingProfiles = parseStringArray(v)
		s.ok("GetChargingProfilesAvailable")
	} else {
		s.fail("GetChargingProfilesAvailable")
	}
	if v, err := c.GetString("GetCurrentChargingProfile"); err == nil {
		s.CurrentChargingProf = v
		s.ok("GetCurrentChargingProfile")
	} else {
		s.fail("GetCurrentChargingProfile")
	}
	if v, err := c.GetString("GetChargingPrioritiesAvailable"); err == nil {
		s.ChargingPriorities = parseStringArray(v)
		s.ok("GetChargingPrioritiesAvailable")
	} else {
		s.fail("GetChargingPrioritiesAvailable")
	}
	if v, err := c.GetString("GetCurrentChargingPriority"); err == nil {
		s.CurrentChargingPrio = v
		s.ok("GetCurrentChargingPriority")
	} else {
		s.fail("GetCurrentChargingPriority")
	}
	var start []int32
	if err := c.GetJSON("GetChargeStartAvailableThresholds", &start); err == nil {
		s.ChargeStartAvailable = start
		s.ok("GetChargeStartAvailableThresholds")
	} else {
		s.fail("GetChargeStartAvailableThresholds")
	}
	var end []int32
	if err := c.GetJSON("GetChargeEndAvailableThresholds", &end); err == nil {
		s.ChargeEndAvailable = end
		s.ok("GetChargeEndAvailableThresholds")
	} else {
		s.fail("GetChargeEndAvailableThresholds")
	}
}

func parseStringArray(raw string) []string {
	// The daemon returns a JSON-encoded array string (e.g. `["a","b"]`).
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		return arr
	}
	// Not a JSON array: treat the whole string as a single value.
	if raw == "" {
		return nil
	}
	return []string{raw}
}

// Refresh fetches the fast cadence or the slow cadence.
func Refresh(c *dbus.Client, s *Snapshot, slow bool) error {
	defer func() {
		if recover() != nil {
			s.Healthy = false
			s.Error = "refresh panic"
		}
	}()
	if slow {
		s.fetchSlow(c)
	} else {
		s.fetchFast(c)
	}
	// Quick reachability check.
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
