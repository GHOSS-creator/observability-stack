function Invoke-LabDocker {
    param([Parameter(ValueFromRemainingArguments, Mandatory)][string[]]$Arguments)
    if ($env:PRZ6_WSL_DOCKER -ne '1') {
        & docker @Arguments
        return
    }

    $env:WSL_UTF8 = '1'
    $distro = 'docker-desktop'
    $tools = '/mnt/host/wsl/docker-desktop/cli-tools'
    $socket = 'unix:///tmp/docker-desktop-root/run/docker.sock'
    $translated = @($Arguments | ForEach-Object {
        if ($_ -match '^([A-Za-z]):[\\/](.*)$') {
            '/mnt/host/' + $Matches[1].ToLowerInvariant() + '/' + $Matches[2].Replace('\', '/')
        } elseif ($_ -match '^(type=bind,source=)([A-Za-z]):[\\/]([^,]+)(,.*)$') {
            $Matches[1] + '/mnt/host/' + $Matches[2].ToLowerInvariant() + '/' + $Matches[3].Replace('\', '/') + $Matches[4]
        } else {
            $_
        }
    })
    if ($translated[0] -eq 'compose') {
        $composeArgs = $translated[1..($translated.Length-1)]
        & wsl.exe -d $distro --exec /usr/bin/env "DOCKER_HOST=$socket" "$tools/usr/local/lib/docker/cli-plugins/docker-compose" @composeArgs
    } else {
        & wsl.exe -d $distro --exec "$tools/usr/bin/docker" -H $socket @translated
    }
}
