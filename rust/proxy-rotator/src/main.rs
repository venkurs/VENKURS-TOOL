//! Proxy rotator HTTP API

use ares_proxy_rotator::{ProxyEndpoint, Rotator};
use axum::{routing::get, Json, Router};
use std::net::SocketAddr;
use std::sync::Arc;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing_subscriber::fmt::init();

    let rotator = Arc::new(Rotator::new(vec![
        ProxyEndpoint {
            url: "socks5://127.0.0.1:9050".into(),
            proxy_type: "tor".into(),
            healthy: true,
            latency_ms: 120,
        },
    ]));

    let app = Router::new().route(
        "/next",
        get({
            let rotator = rotator.clone();
            move || {
                let rotator = rotator.clone();
                async move {
                    Json(rotator.next())
                }
            }
        }),
    );

    let addr = SocketAddr::from(([0, 0, 0, 0], 8081));
    tracing::info!(%addr, "proxy rotator listening");
    let listener = tokio::net::TcpListener::bind(addr).await?;
    axum::serve(listener, app).await?;
    Ok(())
}
