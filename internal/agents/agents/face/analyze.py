"""Face identification module — InsightFace/DeepFace stubs.

Spec: §3 Face identification, liveness, deepfake detection
"""

from __future__ import annotations

from typing import Any


def analyze_face(image_path: str) -> dict[str, Any]:
    """Analyze face in image (stub — wire InsightFace/CompreFace)."""
    return {
        "image": image_path,
        "faces_detected": 0,
        "embeddings": [],
        "liveness_score": 0.0,
        "deepfake_score": 0.0,
        "models": ["insightface", "deepface", "compreface"],
    }
