@echo off
setlocal EnableDelayedExpansion

REM Create backend directories
mkdir backend\internal\api\handler 2>nul
mkdir backend\internal\api\middleware 2>nul
mkdir backend\internal\api\router 2>nul
mkdir backend\internal\service 2>nul
mkdir backend\internal\dao\influxdb 2>nul
mkdir backend\internal\dao\postgres 2>nul
mkdir backend\internal\model\entity 2>nul
mkdir backend\internal\model\dto 2>nul
mkdir backend\internal\model\vo 2>nul
mkdir backend\internal\model\request 2>nul
mkdir backend\internal\pkg\response 2>nul
mkdir backend\internal\pkg\errorx 2>nul
mkdir backend\internal\pkg\logger 2>nul
mkdir backend\internal\pkg\utils 2>nul
mkdir backend\internal\config 2>nul
mkdir backend\pkg\sdk\camera\hikvision 2>nul
mkdir backend\pkg\sdk\camera\dahua 2>nul
mkdir backend\pkg\sdk\camera\ezviz 2>nul
mkdir backend\scripts 2>nul
mkdir backend\deploy 2>nul
mkdir backend\cmd\server 2>nul
mkdir backend\cmd\scheduler 2>nul
mkdir backend\cmd\worker 2>nul

REM Create frontend directories
mkdir frontend\src\components 2>nul
mkdir frontend\src\views 2>nul
mkdir frontend\src\router 2>nul
mkdir frontend\src\stores 2>nul
mkdir frontend\src\api 2>nul
mkdir frontend\src\utils 2>nul
mkdir frontend\src\types 2>nul
mkdir frontend\src\assets 2>nul
mkdir frontend\src\styles 2>nul
mkdir frontend\public 2>nul

REM Create AI engine directories
mkdir ai-engine\app\core 2>nul
mkdir ai-engine\app\models 2>nul
mkdir ai-engine\app\services 2>nul
mkdir ai-engine\app\routers 2>nul
mkdir ai-engine\app\utils 2>nul
mkdir ai-engine\scripts 2>nul
mkdir ai-engine\models 2>nul
mkdir ai-engine\tests 2>nul
mkdir ai-engine\config 2>nul

echo Directory structure created successfully!
