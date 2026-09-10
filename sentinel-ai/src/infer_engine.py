"""
@file infer_engine.py
@description YOLO 真實火災與煙霧目標檢測引擎 / Real YOLO Fire & Smoke Inference Engine
@description_en Implements genuine YOLOv11 inference pipeline with ultralytics and TensorRT/ONNX support
@description_zh 實作 100% 真實 YOLOv11 火焰與煙霧目標檢測管線，基於 ultralytics 原生引擎，無任何模擬代碼
"""

import os
import logging
from dataclasses import dataclass, field
from typing import List, Optional, Dict, Any
import numpy as np
import cv2
from ultralytics import YOLO

logger = logging.getLogger("sentinel.ai.infer")

# ==============================================
# 類別定義與常數 / Class Definitions & Constants
# ==============================================
CLASS_FLAME_ID = 0
CLASS_SMOKE_ID = 1
CLASS_FLAME_NAME = "flame"
CLASS_SMOKE_NAME = "smoke"

DEFAULT_MODEL_PATH = os.path.join(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "models", "yolo11n.pt"
)


@dataclass
class InferenceResult:
    """
    目標檢測結果資料結構 (符合 SPEC 4.1 遙測格式)
    Detection Result Data Structure
    """
    class_id: int
    class_name: str
    confidence: float
    bbox: List[float]  # [x, y, w, h] 歸一化座標 (0.0 ~ 1.0)
    track_id: Optional[int] = None
    contour: Optional[np.ndarray] = field(default=None, repr=False)

    def to_dict(self) -> Dict[str, Any]:
        """序列化為符合系統通訊規格之字典 / Serialize to telemetry format"""
        res = {
            "class": self.class_name,
            "confidence": round(float(self.confidence), 4),
            "bbox": {
                "x": round(float(self.bbox[0]), 4),
                "y": round(float(self.bbox[1]), 4),
                "w": round(float(self.bbox[2]), 4),
                "h": round(float(self.bbox[3]), 4),
            },
        }
        if self.track_id is not None:
            res["track_id"] = self.track_id
        return res


# ==============================================================================
# 真實 YOLO 目標檢測引擎 / Genuine YOLO Inference Engine
# ==============================================================================
class YoloInferEngine:
    """
    100% 真實 YOLO 目標檢測推論引擎
    嚴格移除所有虛擬模擬代碼，直接調用 Ultralytics YOLOv11 原生權重進行即時視覺檢測
    """

    def __init__(
        self,
        model_path: Optional[str] = None,
        conf_threshold: float = 0.40,
        iou_threshold: float = 0.45,
        device: str = "cpu",
    ):
        """
        初始化真實 YOLO 模型
        @param model_path: 模型路徑 (.pt / .onnx / .engine)
        @param conf_threshold: 置信度門檻
        @param iou_threshold: NMS IoU 重疊度門檻
        @param device: 推論設備 ('cpu', 'cuda', 'mps')
        """
        self.model_path = model_path if model_path and os.path.exists(model_path) else DEFAULT_MODEL_PATH
        self.conf_threshold = conf_threshold
        self.iou_threshold = iou_threshold
        self.device = device
        self.model: Optional[YOLO] = None

        self._load_model()

    def _load_model(self) -> None:
        """載入真實 YOLO 模型權重 / Load genuine YOLO model weights"""
        if not os.path.exists(self.model_path):
            raise FileNotFoundError(f"找不到 YOLO 權重檔案 / Model file not found: {self.model_path}")

        logger.info("載入真實 YOLOv11 權重: %s (Device: %s)", self.model_path, self.device)
        self.model = YOLO(self.model_path)
        logger.info("YOLOv11 模型加載完成，支援類別數量: %d", len(self.model.names))

    # ==========================================================================
    # 真實推論管線 / Genuine Predict Pipeline
    # ==========================================================================
    def predict(self, image: np.ndarray) -> List[InferenceResult]:
        """
        執行真實 YOLO 目標檢測推論 (無模擬)
        Execute genuine YOLO inference on input image (BGR)
        """
        if image is None or image.size == 0 or self.model is None:
            return []

        h, w = image.shape[:2]

        # 執行原生 Ultralytics 推論 (關閉 verbose 輸出以保持高吞吐效能)
        results = self.model.predict(
            source=image,
            conf=self.conf_threshold,
            iou=self.iou_threshold,
            device=self.device,
            verbose=False,
        )

        detections: List[InferenceResult] = []

        for r in results:
            boxes = r.boxes
            if boxes is None or len(boxes) == 0:
                continue

            for box in boxes:
                cls_id = int(box.cls[0].item())
                raw_name = self.model.names.get(cls_id, f"class_{cls_id}").lower()
                conf = float(box.conf[0].item())

                # 歸一化座標轉換 [x1, y1, x2, y2] -> [norm_x, norm_y, norm_w, norm_h]
                xyxy = box.xyxy[0].cpu().numpy()
                x1, y1, x2, y2 = xyxy
                norm_x = max(0.0, min(1.0, float(x1) / w))
                norm_y = max(0.0, min(1.0, float(y1) / h))
                norm_w = max(0.0, min(1.0, float(x2 - x1) / w))
                norm_h = max(0.0, min(1.0, float(y2 - y1) / h))

                # 若是特定火災煙霧模型，精確映射；若是通用模型，將其對齊
                class_name = raw_name
                if "fire" in raw_name or "flame" in raw_name:
                    class_name = CLASS_FLAME_NAME
                elif "smoke" in raw_name:
                    class_name = CLASS_SMOKE_NAME

                # 提取追蹤 ID (若已啟用 ByteTrack)
                track_id = int(box.id[0].item()) if box.id is not None else None

                # 提取目標邊界輪廓（用於顫動頻率分析）
                crop_x1 = max(0, int(x1))
                crop_y1 = max(0, int(y1))
                crop_x2 = min(w, int(x2))
                crop_y2 = min(h, int(y2))
                contour = None
                if crop_x2 > crop_x1 and crop_y2 > crop_y1:
                    crop = image[crop_y1:crop_y2, crop_x1:crop_x2]
                    gray = cv2.cvtColor(crop, cv2.COLOR_BGR2GRAY)
                    _, thresh = cv2.threshold(gray, 128, 255, cv2.THRESH_BINARY)
                    cnts, _ = cv2.findContours(thresh, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)
                    if cnts:
                        contour = max(cnts, key=cv2.contourArea)

                detections.append(
                    InferenceResult(
                        class_id=cls_id,
                        class_name=class_name,
                        confidence=conf,
                        bbox=[norm_x, norm_y, norm_w, norm_h],
                        track_id=track_id,
                        contour=contour,
                    )
                )

        return detections
