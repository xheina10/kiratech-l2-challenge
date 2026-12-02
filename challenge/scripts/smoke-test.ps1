$ErrorActionPreference = "Stop"

$hostHeader = "Host: boutique.localhost"
$baseUrl = "http://127.0.0.1:8083"

Write-Host "Checking the shop home page..."

$homeStatus = & curl.exe --silent --show-error `
    --output NUL --write-out "%{http_code}" `
    --header $hostHeader "$baseUrl/"

if ($LASTEXITCODE -ne 0 -or $homeStatus -ne "200") {
    throw "Home-page check failed. HTTP status: $homeStatus"
}

Write-Host "Checking the frontend metric..."

$metrics = & curl.exe --silent --show-error --fail `
    --header $hostHeader "$baseUrl/metrics"

if ($LASTEXITCODE -ne 0) {
    throw "Metrics request failed."
}

if (($metrics -join "`n") -notmatch "(?m)^frontend_home_requests_total\s+\d+\s*$") {
    throw "Expected frontend metric was not found."
}

Write-Host "Smoke test passed: home page returned 200 and the metric is present."