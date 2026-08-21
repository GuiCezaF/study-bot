$envFilePath = ".env"

if (Test-Path $envFilePath) {
    Write-Host "Carregando variaveis do arquivo .env..." -ForegroundColor Green
    foreach ($line in Get-Content $envFilePath) {
        # Ignora linhas em branco ou comentários
        if (![string]::IsNullOrWhiteSpace($line) -and !$line.StartsWith("#")) {
            # Extrai Nome e Valor da variável (suporta valores com '=' dentro)
            $name, $value = $line.Split("=", 2)
            $name = $name.Trim()
            $value = $value.Trim()
            
            # Remove aspas se existirem
            if ($value.StartsWith('"') -and $value.EndsWith('"')) {
                $value = $value.Substring(1, $value.Length - 2)
            } elseif ($value.StartsWith("'") -and $value.EndsWith("'")) {
                $value = $value.Substring(1, $value.Length - 2)
            }
            
            Set-Item -Path "env:\$name" -Value $value
        }
    }
} else {
    Write-Host "Arquivo .env não encontrado na raiz." -ForegroundColor Yellow
}

Write-Host "Iniciando o bot..." -ForegroundColor Cyan
go run ./cmd
