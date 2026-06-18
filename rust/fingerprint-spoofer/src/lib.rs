//! Dynamic persona / device fingerprint profiles for Playwright/CDP

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FingerprintProfile {
    pub persona_id: String,
    pub user_agent: String,
    pub platform: String,
    pub viewport_width: u32,
    pub viewport_height: u32,
    pub device_memory: u8,
    pub hardware_concurrency: u8,
    pub webgl_vendor: String,
    pub webgl_renderer: String,
    pub timezone: String,
    pub locale: String,
}

impl FingerprintProfile {
    pub fn pixel_9() -> Self {
        Self {
            persona_id: "pixel-9-default".into(),
            user_agent: "Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 Chrome/131.0.0.0 Mobile Safari/537.36".into(),
            platform: "Linux armv8l".into(),
            viewport_width: 412,
            viewport_height: 915,
            device_memory: 8,
            hardware_concurrency: 8,
            webgl_vendor: "Qualcomm".into(),
            webgl_renderer: "Adreno (TM) 750".into(),
            timezone: "Europe/Berlin".into(),
            locale: "en-US".into(),
        }
    }

    pub fn to_playwright_context(&self) -> serde_json::Value {
        serde_json::json!({
            "userAgent": self.user_agent,
            "viewport": { "width": self.viewport_width, "height": self.viewport_height },
            "locale": self.locale,
            "timezoneId": self.timezone,
            "deviceScaleFactor": 2.625,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn pixel_9_profile_has_user_agent() {
        let p = FingerprintProfile::pixel_9();
        assert!(p.user_agent.contains("Pixel"));
        assert_eq!(p.viewport_width, 412);
    }

    #[test]
    fn playwright_context_json() {
        let p = FingerprintProfile::pixel_9();
        let ctx = p.to_playwright_context();
        assert!(ctx.get("userAgent").is_some());
    }
}
