<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta http-equiv="X-UA-Compatible" content="IE=edge" />

  <!-- 基础 -->
  <title>{{.Title}}</title>
  <meta name="description" content="{{.Description}}" />
  <meta name="keywords" content="Template, Bomb, Game, Web3" />

  <!-- Open Graph (Facebook, LinkedIn, WhatsApp, iMessage) -->
  <meta property="og:type" content="website" />
  <meta property="og:site_name" content="Template" />
  <meta property="og:title" content="{{.Title}}" />
  <meta property="og:description" content="{{.Description}}" />
  <meta property="og:url" content="{{.URL}}" />
  <meta property="og:image" content="{{.Image}}" />
  <meta property="og:image:secure_url" content="{{.Image}}" />
  <meta property="og:image:type" content="image/png" />
  <meta property="og:image:width" content="1200" />
  <meta property="og:image:height" content="630" />
  <meta property="og:image:alt" content="{{.Title}}" />
  <meta property="og:locale" content="en_US" />

  <!-- Twitter Card -->
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:site" content="@Template" />
  <meta name="twitter:creator" content="@Template" />
  <meta name="twitter:title" content="{{.Title}}" />
  <meta name="twitter:description" content="{{.Description}}" />
  <meta name="twitter:image" content="{{.Image}}" />
  <meta name="twitter:image:alt" content="{{.Title}}" />

  <!-- Telegram -->
  <meta property="telegram:channel" content="@Template" />

  <!-- Discord -->
  <meta name="theme-color" content="#7289da" />

  <!-- 确保在各个平台显示效果 -->
  <link rel="canonical" href="{{.URL}}" />

  <style>
    body {
      margin: 0;
      padding: 0;
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      color: white;
    }
    #app {
      text-align: center;
      padding: 20px;
      max-width: 500px;
    }
    h1 {
      font-size: 2.5em;
      margin-bottom: 0.5em;
    }
    p {
      font-size: 1.2em;
      opacity: 0.9;
      margin-bottom: 1.5em;
    }
    .btn {
      display: inline-block;
      padding: 15px 30px;
      margin: 10px;
      background: white;
      color: #667eea;
      text-decoration: none;
      border-radius: 25px;
      font-size: 1.1em;
      font-weight: bold;
      transition: transform 0.2s;
    }
    .btn:hover {
      transform: scale(1.05);
    }
    #install-prompt {
      display: none;
    }
  </style>
</head>
<body>
  <!-- 用户真正打开时看到的页面 -->
  <div id="app">
    <h1>🐠 Template Bomb 💣</h1>
    <p id="status">Loading the game...</p>
    <div id="install-prompt">
      <p>App is not installed</p>
      <a id="install-link" href="{{.TestFlightURL}}" class="btn">Install</a>
    </div>
  </div>

  <script>
    // 从模板获取参数
    const bombId = "{{.BombID}}";
    const appScheme = `{{.Prefix}}://bomb?id={{ .BombID }}`;
    const universalLink = "{{.URL}}";
    const testFlightUrl = "{{.TestFlightURL}}"; // TestFlight 安装链接
    
    // 检测是否为 iOS 设备
    function isIOS() {
      return /iPhone|iPad|iPod/i.test(navigator.userAgent);
    }

    // 尝试打开 App
    function openApp() {
      const statusEl = document.getElementById('status');
      const installPromptEl = document.getElementById('install-prompt');
      
      if (!isIOS()) {
        statusEl.textContent = "Please open this link on an iOS device";
        return;
      }

      statusEl.textContent = "Opening app...";
      
      // 尝试打开 app scheme
      window.location.href = appScheme;
      
      // 设置超时检测
      const timeout = setTimeout(() => {
        // 如果 2.5 秒后页面还可见，说明 app 未安装
        if (!document.hidden) {
          statusEl.textContent = "App not detected";
          installPromptEl.style.display = "block";
        }
      }, 2500);
      
      // 如果页面失去焦点，说明 app 已打开
      window.addEventListener('blur', () => {
        clearTimeout(timeout);
      });
      
      // 如果页面隐藏，说明 app 已打开
      document.addEventListener('visibilitychange', () => {
        if (document.hidden) {
          clearTimeout(timeout);
        }
      });
    }

    // 页面加载后立即尝试打开 app
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', openApp);
    } else {
      openApp();
    }
  </script>
</body>
</html>