#!/bin/bash
# 使用nohup在后台运行应用，并将日志输出到app.log
nohup ./app -port 80 > app.log 2>&1 &
# 输出进程ID便于后续管理
echo "Application started with PID: $!"