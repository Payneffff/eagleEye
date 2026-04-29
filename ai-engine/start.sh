#!/bin/bash

cd /opt/eagleeye/ai-engine

# 激活虚拟环境
source .venv/bin/activate

# 设置环境变量
export CUDA_VISIBLE_DEVICES=0
export PYTHONPATH=/opt/eagleeye/ai-engine
export LOG_LEVEL=INFO
export HOST=0.0.0.0
export PORT=8004
export ENGINE_PATH=models/yolo11x.engine

# 启动服务
exec uvicorn app.main:app \
    --host $HOST \
    --port $PORT \
    --workers 1 \
    --loop uvloop \
    --access-log \
    --error-logfile /opt/eagleeye/logs/ai-engine.error.log
