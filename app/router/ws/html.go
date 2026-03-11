package ws

const HTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>游戏消息文档</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background-color: #f5f7fa;
            color: #333;
            line-height: 1.6;
        }
        
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background: white;
            min-height: 100vh;
        }
        
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 40px 20px;
            text-align: center;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        
        .header h1 {
            font-size: 2.8rem;
            font-weight: 300;
            margin-bottom: 10px;
        }
        
        .header p {
            font-size: 1.2rem;
            opacity: 0.9;
        }
        
        .loading {
            text-align: center;
            padding: 60px 20px;
            font-size: 1.2rem;
            color: #666;
        }
        
        .global-controls {
            background: #f8f9fa;
            padding: 20px;
            margin: 20px 30px;
            border-radius: 8px;
            display: flex;
            gap: 10px;
            align-items: center;
            border: 1px solid #e9ecef;
        }
        
        .control-btn {
            background: #007bff;
            color: white;
            border: none;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            transition: background-color 0.2s;
        }
        
        .control-btn:hover {
            background: #0056b3;
        }
        
        .control-btn.secondary {
            background: #6c757d;
        }
        
        .control-btn.secondary:hover {
            background: #545b62;
        }
        
        .content {
            padding: 30px;
        }
        
        .kind-section {
            margin-bottom: 40px;
            border-radius: 12px;
            box-shadow: 0 4px 12px rgba(0,0,0,0.08);
            overflow: hidden;
            background: white;
        }
        
        .kind-header {
            background: linear-gradient(135deg, #4a90e2 0%, #357abd 100%);
            color: white;
            padding: 20px 30px;
            cursor: pointer;
            transition: all 0.3s ease;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        
        .kind-header:hover {
            background: linear-gradient(135deg, #357abd 0%, #2868a0 100%);
        }
        
        .kind-title {
            font-size: 1.5rem;
            font-weight: 600;
            display: flex;
            align-items: center;
        }
        
        .kind-icon {
            margin-right: 10px;
            font-size: 1.2rem;
        }
        
        .kind-count {
            background: rgba(255,255,255,0.2);
            padding: 4px 12px;
            border-radius: 20px;
            font-size: 0.9rem;
        }
        
        .expand-arrow {
            font-size: 1.2rem;
            transition: transform 0.3s ease;
        }
        
        .expand-arrow.expanded {
            transform: rotate(180deg);
        }
        
        .kind-content {
            display: none;
            background: #fafbfc;
            padding: 0;
        }
        
        .kind-content.expanded {
            display: block;
            padding: 20px;
        }
        
        .message-card {
            background: white;
            margin-bottom: 16px;
            border-radius: 8px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
            transition: all 0.2s ease;
            width: 100%;
        }
        
        .message-card:hover {
            background: #f8f9fa;
            transform: translateY(-2px);
            box-shadow: 0 4px 12px rgba(0,0,0,0.15);
        }
        
        .message-header {
            padding: 20px;
            border-left: 4px solid #4a90e2;
            border-radius: 8px 8px 0 0;
        }
        
        .message-title {
            font-size: 1.4rem;
            font-weight: 600;
            color: #2c3e50;
            margin-bottom: 15px;
            display: flex;
            align-items: center;
        }
        
        .message-id {
            background: #e3f2fd;
            color: #1976d2;
            padding: 4px 10px;
            border-radius: 6px;
            font-size: 0.8rem;
            font-weight: 700;
            margin-right: 12px;
            font-family: 'Monaco', 'Consolas', monospace;
        }
        
        .message-meta {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
        }
        
        .meta-item {
            display: flex;
            align-items: center;
        }
        
        .meta-label {
            font-weight: 600;
            color: #5a6c7d;
            margin-right: 10px;
            min-width: 60px;
        }
        
        .meta-value {
            background: #f1f8ff;
            padding: 6px 12px;
            border-radius: 6px;
            font-family: 'Monaco', 'Consolas', monospace;
            font-size: 0.85rem;
            border: 1px solid #e3f2fd;
        }
        
        .struct-section {
            margin-top: 20px;
            padding: 20px 0;
            border-top: 1px solid #eee;
        }
        
        .struct-toggle {
            cursor: pointer;
            color: #4a90e2;
            font-weight: 600;
            padding: 8px 0;
            display: flex;
            align-items: center;
            transition: color 0.2s ease;
        }
        
        .struct-toggle:hover {
            color: #357abd;
        }
        
        .struct-toggle-icon {
            margin-right: 8px;
            transition: transform 0.3s ease;
        }
        
        .struct-toggle-icon.expanded {
            transform: rotate(90deg);
        }
        
        .struct-content {
            max-height: 0;
            overflow: hidden;
            transition: max-height 0.3s ease;
        }
        
        .struct-content.expanded {
            max-height: 2000px;
            padding-top: 15px;
        }
        
        .json-structure {
            background: #f8f9fa;
            border: 1px solid #e9ecef;
            border-radius: 8px;
            padding: 20px;
            font-family: 'Monaco', 'Consolas', monospace;
            font-size: 0.9rem;
            line-height: 1.6;
            overflow-x: auto;
            position: relative;
        }
        
        .json-copy-btn {
            position: absolute;
            top: 10px;
            right: 10px;
            background: #28a745;
            color: white;
            border: none;
            padding: 4px 8px;
            border-radius: 3px;
            cursor: pointer;
            font-size: 12px;
            opacity: 0.8;
            transition: opacity 0.2s;
        }
        
        .json-copy-btn:hover {
            opacity: 1;
        }
        
        .json-copy-btn.copied {
            background: #17a2b8;
        }
        
        .field-name {
            color: #d73a49;
            font-weight: 600;
        }
        
        .field-type {
            color: #6f42c1;
            font-style: italic;
            font-size: 0.8rem;
        }
        
        .field-value {
            color: #005cc5;
        }
        
        .stats {
            background: linear-gradient(135deg, #f8f9fa 0%, #e9ecef 100%);
            padding: 30px;
            text-align: center;
            color: #6c757d;
            font-style: italic;
            margin-top: 40px;
        }
        
        .error {
            background: #fff3cd;
            border: 1px solid #ffeaa7;
            color: #856404;
            padding: 20px;
            border-radius: 8px;
            margin: 20px;
            text-align: center;
        }
        
        @media (max-width: 768px) {
            .header h1 {
                font-size: 2.2rem;
            }
            
            .content {
                padding: 20px;
            }
            
            .message-header {
                padding: 20px;
            }
            
            .message-meta {
                grid-template-columns: 1fr;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🎮 游戏消息文档</h1>
            <p>WebSocket 游戏消息协议 - 按类型分组展示</p>
        </div>
        
        <div class="loading" id="loading">
            正在加载消息数据...
        </div>
        
        <div class="global-controls" id="global-controls" style="display: none;">
            <span><strong>消息结构控制:</strong></span>
            <button class="control-btn" onclick="expandAllStructs()">展开全部结构</button>
            <button class="control-btn secondary" onclick="collapseAllStructs()">折叠全部结构</button>
            <button class="control-btn" onclick="expandAllKinds()">展开全部分组</button>
            <button class="control-btn secondary" onclick="collapseAllKinds()">折叠全部分组</button>
        </div>
        
        <div class="content" id="content" style="display: none;">
            <!-- 内容将通过JavaScript动态生成 -->
        </div>
        
        <div class="stats" id="stats" style="display: none;">
            <!-- 统计信息将通过JavaScript生成 -->
        </div>
    </div>

    <script>
        // 获取游戏消息数据
        async function fetchGameMessages() {
            try {
                const response = await fetch('/api/v1/game/messages');
                if (!response.ok) {
                    throw new Error('Failed to fetch messages: ' + response.status + ' ' + response.statusText);
                }
                const result = await response.json();
                // 检查是否有包装的响应格式
                const messages = result.data || result;
                return messages;
            } catch (error) {
                console.error('Error fetching messages:', error);
                showError('获取消息数据失败：' + error.message);
                return null;
            }
        }

        // 显示错误信息
        function showError(message) {
            document.getElementById('loading').style.display = 'none';
            document.getElementById('content').innerHTML = 
                '<div class="error">❌ ' + message + '</div>';
            document.getElementById('content').style.display = 'block';
        }

        // 按kind分组消息
        function groupMessagesByKind(messages) {
            const groups = {};
            
            messages.forEach(msg => {
                if (!groups[msg.kind]) {
                    groups[msg.kind] = [];
                }
                groups[msg.kind].push(msg);
            });
            
            // 按kind排序
            const sortedGroups = {};
            Object.keys(groups).sort().forEach(key => {
                sortedGroups[key] = groups[key];
            });
            
            return sortedGroups;
        }

        // 获取kind的图标
        function getKindIcon(kind) {
            const icons = {
                'error': '❌',
                'room': '🏠', 
                'game': '🎮',
                'user': '👤',
                'chat': '💬'
            };
            return icons[kind] || '📝';
        }

        // 生成字段结构HTML（支持嵌套显示）
        function generateFieldsHTML(fields, msgId) {
            if (!fields || fields.length === 0) {
                const emptyJson = '// 空结构';
                return '<div class="json-structure">' +
                       '<button class="json-copy-btn" data-json="' + emptyJson + '" onclick="copyJsonFromButton(this)">复制</button>' +
                       emptyJson + '</div>';
            }

            // 递归生成完整的JSON对象（包含嵌套结构）
            function buildCompleteJson(fieldList) {
                const jsonObj = {};
                fieldList.forEach(field => {
                    let example = field.example;
                    
                    // 如果有嵌套字段，使用嵌套结构
                    if (field.nested_fields && field.nested_fields.length > 0) {
                        if (Array.isArray(example)) {
                            // 处理数组类型的嵌套结构
                            const nestedObj = buildCompleteJson(field.nested_fields);
                            example = [nestedObj];
                        } else if (typeof example === 'object' && example !== null && !Array.isArray(example)) {
                            // 处理对象类型的嵌套结构
                            example = buildCompleteJson(field.nested_fields);
                        }
                    }
                    
                    // 处理示例值
                    if (typeof example === 'string') {
                        example = example.replace(/^"/, '').replace(/"$/, '');
                    } else if (example === null || example === undefined) {
                        example = null;
                    }
                    
                    jsonObj[field.json_name] = example;
                });
                return jsonObj;
            }
            
            // 生成完整的JSON对象
            const completeJsonObj = buildCompleteJson(fields);
            
            // 格式化JSON字符串
            const jsonString = JSON.stringify(completeJsonObj, null, 2);
            const copyId = 'copy-' + msgId;
            
            // 安全地编码JSON字符串用于HTML属性 - 正确的转义顺序很重要
            const encodedJson = jsonString
                .replace(/\\/g, '\\\\')          // 反斜杠必须首先转义
                .replace(/"/g, '\\"')            // 转义双引号
                .replace(/'/g, "\\'")            // 转义单引号
                .replace(/\n/g, '\\n')           // 转义换行符
                .replace(/\r/g, '\\r');          // 转义回车符
            
            // 生成带语法高亮的HTML
            let html = '<div class="json-structure">';
            
            // 使用 data 属性存储 JSON 数据，避免在 onclick 属性中直接传递复杂字符串
            html += '<button class="json-copy-btn" id="' + copyId + '" data-json="' + 
                    encodedJson.replace(/"/g, '&quot;') + '" onclick="copyJsonFromButton(this)">复制</button>';
            
            // 添加语法高亮的JSON
            const highlightedJson = jsonString
                .replace(/("[\w_/]+"):/g, '<span class="field-name">$1</span>:')
                .replace(/: (".*?")/g, ': <span class="field-value">$1</span>')
                .replace(/: ([\d.]+)/g, ': <span class="field-value">$1</span>')
                .replace(/: (null|true|false)/g, ': <span class="field-value">$1</span>');
            
            html += '<pre>' + highlightedJson + '</pre>';
            
            // 生成字段说明（包含嵌套字段）
            html += '<div style="margin-top: 15px; font-size: 0.8rem; color: #6c757d;">';
            html += '<strong>📋 字段说明:</strong><br>';
            
            function generateFieldDescriptions(fieldList, indent = 0) {
                let descriptions = '';
                const indentStr = '&nbsp;'.repeat(indent * 4);
                
                fieldList.forEach(field => {
                    descriptions += indentStr + '<code>' + field.json_name + '</code>: ' + field.type;
                    
                    // 添加字段注释（如果有的话）
                    if (field.comment) {
                        descriptions += ' <span style="color: #007bff; font-style: italic;">// ' + field.comment + '</span>';
                    }
                    
                    if (field.nested_fields && field.nested_fields.length > 0) {
                        descriptions += ' <span style="color: #28a745;">📁</span><br>';
                        descriptions += generateFieldDescriptions(field.nested_fields, indent + 1);
                    } else {
                        descriptions += '<br>';
                    }
                });
                
                return descriptions;
            }
            
            html += generateFieldDescriptions(fields);
            html += '</div>';
            
            html += '</div>';
            
            return html;
        }

        // 渲染消息内容
        function renderMessages(messages) {
            if (!messages || messages.length === 0) {
                showError('没有找到消息数据');
                return;
            }
            
            const groupedMessages = groupMessagesByKind(messages);
            const contentEl = document.getElementById('content');
            
            let html = '';
            let totalMessages = 0;
            
            Object.keys(groupedMessages).forEach(kind => {
                const kindMessages = groupedMessages[kind];
                totalMessages += kindMessages.length;
                
                html += '<div class="kind-section">';
                html += '<div class="kind-header" onclick="toggleKindSection(this)">';
                html += '<div class="kind-title">';
                html += '<span class="kind-icon">' + getKindIcon(kind) + '</span>';
                html += kind.toUpperCase() + ' 消息';
                html += '</div>';
                html += '<div style="display: flex; align-items: center;">';
                html += '<span class="kind-count">' + kindMessages.length + ' 条</span>';
                html += '<span class="expand-arrow">▼</span>';
                html += '</div>';
                html += '</div>';
                
                html += '<div class="kind-content expanded">';
                
                kindMessages.forEach(msg => {
                    html += '<div class="message-card">';
                    html += '<div class="message-header">';
                    
                    html += '<div class="message-title">';
                    html += '<span class="message-id">ID ' + msg.id + '</span>';
                    html += msg.desc;
                    html += '</div>';
                    
                    html += '<div class="message-meta">';
                    html += '<div class="meta-item">';
                    html += '<span class="meta-label">类型:</span>';
                    html += '<span class="meta-value">' + msg.kind + '</span>';
                    html += '</div>';
                    html += '<div class="meta-item">';
                    html += '<span class="meta-label">描述:</span>';
                    html += '<span class="meta-value">' + msg.desc + '</span>';
                    html += '</div>';
                    html += '</div>';
                    
                    if (msg.fields && msg.fields.length > 0) {
                        html += '<div class="struct-section">';
                        html += '<div class="struct-toggle" onclick="toggleStruct(this)">';
                        html += '<span class="struct-toggle-icon">▶</span>';
                        html += '📋 消息结构 (' + msg.fields.length + ' 个字段)';
                        html += '</div>';
                        html += '<div class="struct-content">';
                        html += generateFieldsHTML(msg.fields, msg.id);
                        html += '</div>';
                        html += '</div>';
                    } else {
                        html += '<div class="struct-section">';
                        html += '<div class="struct-toggle" onclick="toggleStruct(this)">';
                        html += '<span class="struct-toggle-icon">▶</span>';
                        html += '📋 消息结构 (空)';
                        html += '</div>';
                        html += '<div class="struct-content">';
                        html += generateFieldsHTML(null, msg.id);
                        html += '</div>';
                        html += '</div>';
                    }
                    
                    html += '</div>';
                    html += '</div>';
                });
                
                html += '</div>';
                html += '</div>';
            });
            
            contentEl.innerHTML = html;
            
            // 显示统计信息
            const statsEl = document.getElementById('stats');
            statsEl.innerHTML = '总共 ' + Object.keys(groupedMessages).length + ' 个消息类型，' + 
                              totalMessages + ' 条消息 | 生成时间: ' + new Date().toLocaleString();
            statsEl.style.display = 'block';
            
            // 隐藏加载提示，显示内容
            document.getElementById('loading').style.display = 'none';
            contentEl.style.display = 'block';
            
            // 显示控制按钮 (放在最后确保DOM已经更新)
            const globalControls = document.getElementById('global-controls');
            console.log('Global controls element:', globalControls);
            if (globalControls) {
                globalControls.style.display = 'flex';
                console.log('Global controls display set to flex');
            } else {
                console.error('Global controls element not found');
            }
        }

        // 切换kind分组的展开/收起
        function toggleKindSection(header) {
            const content = header.nextElementSibling;
            const arrow = header.querySelector('.expand-arrow');
            
            if (content.classList.contains('expanded')) {
                content.classList.remove('expanded');
                arrow.classList.remove('expanded');
                arrow.textContent = '▶';
            } else {
                content.classList.add('expanded');
                arrow.classList.add('expanded'); 
                arrow.textContent = '▼';
            }
        }

        // 切换结构的展开/收起
        function toggleStruct(toggle) {
            const content = toggle.nextElementSibling;
            const icon = toggle.querySelector('.struct-toggle-icon');
            
            if (content.classList.contains('expanded')) {
                content.classList.remove('expanded');
                icon.classList.remove('expanded');
                icon.textContent = '▶';
            } else {
                content.classList.add('expanded');
                icon.classList.add('expanded');
                icon.textContent = '▼';
            }
        }

        // 从按钮的 data 属性获取 JSON 并复制到剪贴板
        function copyJsonFromButton(button) {
            // 从 data-json 属性获取 JSON 字符串
            let jsonString = button.getAttribute('data-json');
            if (!jsonString) {
                console.error('按钮缺少 data-json 属性');
                showCopyError(button);
                return;
            }
            
            // 解码 HTML 实体
            jsonString = jsonString.replace(/&quot;/g, '"');
            
            // 正确地解码字符串：将HTML编码的字符串还原为原始JSON
            const cleanJson = jsonString
                .replace(/\\n/g, '\n')           // 换行符
                .replace(/\\r/g, '\r')           // 回车符
                .replace(/\\"/g, '"')            // 双引号
                .replace(/\\'/g, "'")            // 单引号（如果有的话）
                .replace(/\\\\/g, '\\');         // 反斜杠（必须放在最后）
            
            console.log('准备复制的JSON:', cleanJson); // 调试信息
            
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(cleanJson).then(function() {
                    showCopySuccess(button);
                }).catch(function(err) {
                    console.error('Clipboard API 复制失败:', err);
                    fallbackCopyTextToClipboard(cleanJson, button);
                });
            } else {
                console.log('Clipboard API 不可用，使用备用方法');
                fallbackCopyTextToClipboard(cleanJson, button);
            }
        }

        // 复制JSON到剪贴板（保留旧函数以兼容性）
        function copyJsonToClipboard(button, jsonString) {
            // 正确地解码字符串：将HTML编码的字符串还原为原始JSON
            const cleanJson = jsonString
                .replace(/\\n/g, '\n')           // 换行符
                .replace(/\\r/g, '\r')           // 回车符
                .replace(/\\"/g, '"')            // 双引号
                .replace(/\\'/g, "'")            // 单引号（如果有的话）
                .replace(/\\\\/g, '\\');         // 反斜杠（必须放在最后）
            
            console.log('准备复制的JSON:', cleanJson); // 调试信息
            
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(cleanJson).then(function() {
                    showCopySuccess(button);
                }).catch(function(err) {
                    console.error('Clipboard API 复制失败:', err);
                    fallbackCopyTextToClipboard(cleanJson, button);
                });
            } else {
                console.log('Clipboard API 不可用，使用备用方法');
                fallbackCopyTextToClipboard(cleanJson, button);
            }
        }

        // 备用复制方法
        function fallbackCopyTextToClipboard(text, button) {
            const textArea = document.createElement("textarea");
            textArea.value = text;
            textArea.style.position = "fixed";
            textArea.style.left = "-999999px";
            textArea.style.top = "-999999px";
            document.body.appendChild(textArea);
            textArea.focus();
            textArea.select();
            
            try {
                const successful = document.execCommand('copy');
                if (successful) {
                    showCopySuccess(button);
                } else {
                    showCopyError(button);
                }
            } catch (err) {
                showCopyError(button);
            }
            
            document.body.removeChild(textArea);
        }

        // 显示复制成功
        function showCopySuccess(button) {
            const originalText = button.textContent;
            button.textContent = '已复制!';
            button.classList.add('copied');
            setTimeout(function() {
                button.textContent = originalText;
                button.classList.remove('copied');
            }, 2000);
        }

        // 显示复制失败
        function showCopyError(button) {
            const originalText = button.textContent;
            button.textContent = '复制失败';
            button.style.backgroundColor = '#dc3545';
            setTimeout(function() {
                button.textContent = originalText;
                button.style.backgroundColor = '';
            }, 2000);
        }

        // 展开全部消息结构
        function expandAllStructs() {
            const structToggles = document.querySelectorAll('.struct-toggle');
            structToggles.forEach(function(toggle) {
                const content = toggle.nextElementSibling;
                const icon = toggle.querySelector('.struct-toggle-icon');
                
                if (!content.classList.contains('expanded')) {
                    content.classList.add('expanded');
                    icon.classList.add('expanded');
                    icon.textContent = '▼';
                }
            });
        }

        // 折叠全部消息结构
        function collapseAllStructs() {
            const structToggles = document.querySelectorAll('.struct-toggle');
            structToggles.forEach(function(toggle) {
                const content = toggle.nextElementSibling;
                const icon = toggle.querySelector('.struct-toggle-icon');
                
                if (content.classList.contains('expanded')) {
                    content.classList.remove('expanded');
                    icon.classList.remove('expanded');
                    icon.textContent = '▶';
                }
            });
        }

        // 展开全部消息分组
        function expandAllKinds() {
            const kindHeaders = document.querySelectorAll('.kind-header');
            kindHeaders.forEach(function(header) {
                const content = header.nextElementSibling;
                const arrow = header.querySelector('.expand-arrow');
                
                if (!content.classList.contains('expanded')) {
                    content.classList.add('expanded');
                    arrow.classList.add('expanded');
                    arrow.textContent = '▼';
                }
            });
        }

        // 折叠全部消息分组
        function collapseAllKinds() {
            const kindHeaders = document.querySelectorAll('.kind-header');
            kindHeaders.forEach(function(header) {
                const content = header.nextElementSibling;
                const arrow = header.querySelector('.expand-arrow');
                
                if (content.classList.contains('expanded')) {
                    content.classList.remove('expanded');
                    arrow.classList.remove('expanded');
                    arrow.textContent = '▶';
                }
            });
        }

        // 页面加载完成后获取数据
        document.addEventListener('DOMContentLoaded', async function() {
            console.log('页面DOM加载完成，开始获取数据...');
            const result = await fetchGameMessages();
            console.log('获取到的消息数据:', result);
            if (result && result.messages) {
                console.log('开始渲染消息...');
                renderMessages(result.messages);
                
                // 默认展开所有分组
                setTimeout(function() {
                    const kindHeaders = document.querySelectorAll('.kind-header');
                    kindHeaders.forEach(function(header) {
                        const content = header.nextElementSibling;
                        const arrow = header.querySelector('.expand-arrow');
                        if (!content.classList.contains('expanded')) {
                            content.classList.add('expanded');
                            arrow.textContent = '▼';
                        }
                    });
                }, 100);
                
            } else {
                console.error('没有获取到消息数据');
            }
        });
    </script>
</body>
</html>`
