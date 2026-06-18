//! ARES parser service entrypoint

use ares_parser::parse;
use tracing_subscriber::EnvFilter;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    tracing_subscriber::fmt()
        .with_env_filter(EnvFilter::from_default_env())
        .init();

    let sample = br#"{"entity": "example"}"#;
    let chunks = parse("stdin", "application/json", sample)?;
    tracing::info!(count = chunks.len(), "parsed chunks");
    Ok(())
}
