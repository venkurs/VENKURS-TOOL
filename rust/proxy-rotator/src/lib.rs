//! Proxy rotator with health checks and fingerprint-aware selection
//! Spec: §1 Network masking, proxy farms, ML anti-ban (stub)

use serde::{Deserialize, Serialize};
use std::sync::{Arc, Mutex};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ProxyEndpoint {
    pub url: String,
    pub proxy_type: String, // residential, mobile, tor, datacenter
    pub healthy: bool,
    pub latency_ms: u64,
}

/// Rotating proxy pool with round-robin + health filtering.
pub struct Rotator {
    pool: Arc<Mutex<Vec<ProxyEndpoint>>>,
    index: Arc<Mutex<usize>>,
}

impl Rotator {
    pub fn new(endpoints: Vec<ProxyEndpoint>) -> Self {
        Self {
            pool: Arc::new(Mutex::new(endpoints)),
            index: Arc::new(Mutex::new(0)),
        }
    }

    /// Next returns the next healthy proxy.
    /// TODO(§1): ML-based anti-ban prediction, geo affinity.
    pub fn next(&self) -> Option<ProxyEndpoint> {
        let pool = self.pool.lock().ok()?;
        let healthy: Vec<_> = pool.iter().filter(|p| p.healthy).cloned().collect();
        if healthy.is_empty() {
            return None;
        }
        let mut idx = self.index.lock().ok()?;
        let proxy = healthy[*idx % healthy.len()].clone();
        *idx = idx.wrapping_add(1);
        Some(proxy)
    }
}
