/**
 * Simple Coze Studio 前端应用
 * 
 * 这是一个单页面应用，提供了与 AI Agent 交互的完整用户界面
 * 主要功能包括：会话管理、消息发送接收、工具查看等
 */

/**
 * CozeStudio 主应用类
 * 管理整个前端应用的状态和交互逻辑
 */
class CozeStudio {
    constructor() {
        // 应用状态变量
        this.currentSessionId = null;  // 当前选中的会话 ID
        this.sessions = [];           // 所有会话的缓存列表
        this.tools = [];              // 所有可用工具的缓存列表
        
        // 初始化应用
        this.init();
    }

    /**
     * 应用初始化方法
     * 按顺序执行事件绑定、数据加载等初始化任务
     */
    async init() {
        this.bindEvents();        // 绑定所有 DOM 事件
        await this.loadSessions(); // 加载会话列表
        await this.loadTools();    // 加载工具列表
    }

    /**
     * 绑定所有 DOM 事件监听器
     * 统一管理所有用户交互事件
     */
    bindEvents() {
        // 新建会话按钮点击事件
        document.getElementById('new-session-btn').addEventListener('click', () => {
            this.showNewSessionModal();
        });

        // 工具箱按钮点击事件
        document.getElementById('tools-btn').addEventListener('click', () => {
            this.showToolsModal();
        });

        // 发送消息按钮点击事件
        document.getElementById('send-btn').addEventListener('click', () => {
            this.sendMessage();
        });

        // 消息输入框回车发送事件
        // 支持 Shift+Enter 换行，Enter 直接发送
        document.getElementById('message-input').addEventListener('keypress', (e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault(); // 阻止默认的换行行为
                this.sendMessage();
            }
        });

        // 新建会话模态框相关事件
        document.getElementById('cancel-session-btn').addEventListener('click', () => {
            this.hideNewSessionModal();
        });

        document.getElementById('create-session-btn').addEventListener('click', () => {
            this.createSession();
        });

        // 工具箱模态框关闭事件
        document.getElementById('close-tools-btn').addEventListener('click', () => {
            this.hideToolsModal();
        });

        // 点击模态框外部关闭
        document.getElementById('new-session-modal').addEventListener('click', (e) => {
            if (e.target.id === 'new-session-modal') {
                this.hideNewSessionModal();
            }
        });

        document.getElementById('tools-modal').addEventListener('click', (e) => {
            if (e.target.id === 'tools-modal') {
                this.hideToolsModal();
            }
        });
    }

    /**
     * 通用 API 调用方法
     * 处理与后端服务器的所有 HTTP 通信
     * 
     * @param {string} url - API 端点 URL（相对或绝对路径）
     * @param {Object} options - fetch 选项对象
     * @returns {Promise<Object>} API 响应的 JSON 数据
     */
    async apiCall(url, options = {}) {
        try {
            // 如果是相对路径，添加后端服务器地址
            // 这样支持前后端分离部署（前端3000端口，后端8080端口）
            const baseURL = 'http://localhost:8080';
            const fullURL = url.startsWith('/') ? baseURL + url : url;
            
            // 发送 HTTP 请求
            const response = await fetch(fullURL, {
                headers: {
                    'Content-Type': 'application/json', // 默认 JSON 格式
                    ...options.headers                  // 允许覆盖或添加额外头部
                },
                ...options // 传递其他 fetch 选项（method、body 等）
            });

            // 检查响应状态
            if (!response.ok) {
                const error = await response.json();
                throw new Error(error.error || `HTTP ${response.status}`);
            }

            return await response.json(); // 解析并返回 JSON 数据
        } catch (error) {
            console.error('API 调用失败:', error);
            this.showError(error.message); // 显示错误提示给用户
            throw error; // 重新抛出错误供调用者处理
        }
    }

    /**
     * 从服务器加载会话列表
     * 获取用户的所有对话会话并更新本地缓存
     */
    async loadSessions() {
        try {
            const response = await this.apiCall('/api/sessions');
            this.sessions = response.data || []; // 更新本地会话缓存
            this.renderSessionList();           // 重新渲染会话列表 UI
        } catch (error) {
            console.error('加载会话失败:', error);
        }
    }

    /**
     * 渲染会话列表到 DOM
     * 根据当前会话数据生成 HTML 并更新界面
     */
    renderSessionList() {
        const sessionList = document.getElementById('session-list');
        
        // 如果没有会话，显示空状态
        if (this.sessions.length === 0) {
            sessionList.innerHTML = `
                <div class="text-center text-gray-500 py-4">
                    <i class="fas fa-comments text-2xl mb-2"></i>
                    <p>暂无会话</p>
                </div>
            `;
            return;
        }

        sessionList.innerHTML = this.sessions.map(session => `
            <div class="session-item p-3 rounded-lg border cursor-pointer hover:bg-blue-50 ${session.id === this.currentSessionId ? 'bg-blue-100 border-blue-300' : 'border-gray-200'}"
                 onclick="app.selectSession('${session.id}')">
                <div class="flex justify-between items-start">
                    <div class="flex-1">
                        <h4 class="font-medium text-gray-800 truncate">${session.title}</h4>
                        <p class="text-sm text-gray-600 mt-1">
                            ${new Date(session.updated_at).toLocaleDateString()}
                        </p>
                    </div>
                    <button class="text-gray-400 hover:text-red-600 ml-2" 
                            onclick="event.stopPropagation(); app.deleteSession('${session.id}')">
                        <i class="fas fa-trash text-sm"></i>
                    </button>
                </div>
            </div>
        `).join('');
    }

    // 选择会话
    async selectSession(sessionId) {
        this.currentSessionId = sessionId;
        const session = this.sessions.find(s => s.id === sessionId);
        
        if (session) {
            document.getElementById('current-session-title').textContent = session.title;
            document.getElementById('current-session-info').textContent = 
                `模型: ${session.agent_config?.model || 'gpt-3.5-turbo'} | 创建时间: ${new Date(session.created_at).toLocaleDateString()}`;
            
            // 启用输入
            document.getElementById('message-input').disabled = false;
            document.getElementById('send-btn').disabled = false;
            
            // 加载消息历史
            await this.loadMessages();
            
            // 更新会话列表样式
            this.renderSessionList();
        }
    }

    // 加载消息
    async loadMessages() {
        if (!this.currentSessionId) return;

        try {
            const response = await this.apiCall(`/api/sessions/${this.currentSessionId}/messages`);
            const messages = response.data || [];
            this.renderMessages(messages);
        } catch (error) {
            console.error('加载消息失败:', error);
        }
    }

    // 渲染消息
    renderMessages(messages) {
        const chatMessages = document.getElementById('chat-messages');
        
        if (messages.length === 0) {
            chatMessages.innerHTML = `
                <div class="text-center text-gray-500">
                    <i class="fas fa-robot text-4xl mb-4"></i>
                    <p>开始您的对话吧!</p>
                </div>
            `;
            return;
        }

        chatMessages.innerHTML = messages.map(message => this.renderMessage(message)).join('');
        chatMessages.scrollTop = chatMessages.scrollHeight;
    }

    // 渲染单条消息
    renderMessage(message) {
        const time = new Date(message.created_at).toLocaleTimeString();
        
        switch (message.type) {
            case 'user':
                return `
                    <div class="flex justify-end">
                        <div class="bg-blue-600 text-white rounded-lg px-4 py-2 max-w-xs lg:max-w-md">
                            <div class="message-content">${this.escapeHtml(message.content)}</div>
                            <div class="text-xs opacity-75 mt-1">${time}</div>
                        </div>
                    </div>
                `;
            
            case 'assistant':
                return `
                    <div class="flex justify-start">
                        <div class="bg-gray-200 text-gray-800 rounded-lg px-4 py-2 max-w-xs lg:max-w-md">
                            <div class="message-content">${this.escapeHtml(message.content)}</div>
                            <div class="text-xs opacity-75 mt-1">${time}</div>
                        </div>
                    </div>
                `;
            
            case 'thinking':
                return `
                    <div class="flex justify-start">
                        <div class="thinking-message rounded-lg px-4 py-2 max-w-xs lg:max-w-md">
                            <div class="flex items-center mb-2">
                                <i class="fas fa-brain mr-2"></i>
                                <span class="text-sm font-medium">思考中...</span>
                            </div>
                            <div class="message-content text-sm">${this.escapeHtml(message.content)}</div>
                            <div class="text-xs opacity-75 mt-1">${time}</div>
                        </div>
                    </div>
                `;
            
            case 'tool':
                if (message.tool_call) {
                    return `
                        <div class="flex justify-center">
                            <div class="tool-call-message rounded-lg px-4 py-2 max-w-xs lg:max-w-md">
                                <div class="flex items-center mb-2">
                                    <i class="fas fa-tools mr-2"></i>
                                    <span class="text-sm font-medium">调用工具: ${message.tool_call.name}</span>
                                </div>
                                ${message.tool_result ? `
                                    <div class="text-sm mt-2">
                                        <div class="font-medium">结果:</div>
                                        <div class="message-content mt-1">${this.escapeHtml(message.tool_result.result)}</div>
                                    </div>
                                ` : ''}
                                <div class="text-xs opacity-75 mt-1">${time}</div>
                            </div>
                        </div>
                    `;
                }
                break;
            
            default:
                return '';
        }
    }

    // 发送消息
    async sendMessage() {
        if (!this.currentSessionId) {
            this.showError('请先选择一个会话');
            return;
        }

        const input = document.getElementById('message-input');
        const content = input.value.trim();
        
        if (!content) return;

        // 清空输入框并禁用
        input.value = '';
        input.disabled = true;
        document.getElementById('send-btn').disabled = true;

        // 显示加载状态
        const chatMessages = document.getElementById('chat-messages');
        const loadingMessage = document.createElement('div');
        loadingMessage.className = 'flex justify-center';
        loadingMessage.innerHTML = `
            <div class="bg-gray-200 rounded-lg px-4 py-2">
                <div class="flex items-center">
                    <div class="loading mr-2"></div>
                    <span class="text-sm">AI 正在思考...</span>
                </div>
            </div>
        `;
        chatMessages.appendChild(loadingMessage);
        chatMessages.scrollTop = chatMessages.scrollHeight;

        try {
            const response = await this.apiCall(`/api/sessions/${this.currentSessionId}/messages`, {
                method: 'POST',
                body: JSON.stringify({ content })
            });

            // 移除加载消息
            loadingMessage.remove();

            // 重新加载消息
            await this.loadMessages();

        } catch (error) {
            // 移除加载消息
            loadingMessage.remove();
            console.error('发送消息失败:', error);
        } finally {
            // 重新启用输入
            input.disabled = false;
            document.getElementById('send-btn').disabled = false;
            input.focus();
        }
    }

    // 显示新建会话模态框
    showNewSessionModal() {
        document.getElementById('new-session-modal').classList.remove('hidden');
        document.getElementById('new-session-modal').classList.add('flex');
        document.getElementById('session-title-input').focus();
    }

    // 隐藏新建会话模态框
    hideNewSessionModal() {
        document.getElementById('new-session-modal').classList.add('hidden');
        document.getElementById('new-session-modal').classList.remove('flex');
        document.getElementById('session-title-input').value = '';
    }

    // 创建会话
    async createSession() {
        const titleInput = document.getElementById('session-title-input');
        const title = titleInput.value.trim();
        
        if (!title) {
            this.showError('请输入会话标题');
            return;
        }

        try {
            await this.apiCall('/api/sessions', {
                method: 'POST',
                body: JSON.stringify({ title })
            });

            this.hideNewSessionModal();
            await this.loadSessions();
            this.showSuccess('会话创建成功');
        } catch (error) {
            console.error('创建会话失败:', error);
        }
    }

    // 删除会话
    async deleteSession(sessionId) {
        if (!confirm('确定要删除这个会话吗？')) return;

        try {
            await this.apiCall(`/api/sessions/${sessionId}`, {
                method: 'DELETE'
            });

            if (this.currentSessionId === sessionId) {
                this.currentSessionId = null;
                document.getElementById('current-session-title').textContent = '选择一个会话开始对话';
                document.getElementById('current-session-info').textContent = '';
                document.getElementById('message-input').disabled = true;
                document.getElementById('send-btn').disabled = true;
                document.getElementById('chat-messages').innerHTML = `
                    <div class="text-center text-gray-500">
                        <i class="fas fa-robot text-4xl mb-4"></i>
                        <p>选择一个会话开始对话</p>
                    </div>
                `;
            }

            await this.loadSessions();
            this.showSuccess('会话删除成功');
        } catch (error) {
            console.error('删除会话失败:', error);
        }
    }

    // 加载工具
    async loadTools() {
        try {
            const response = await this.apiCall('/api/tools');
            this.tools = response.data || [];
        } catch (error) {
            console.error('加载工具失败:', error);
        }
    }

    // 显示工具箱模态框
    showToolsModal() {
        document.getElementById('tools-modal').classList.remove('hidden');
        document.getElementById('tools-modal').classList.add('flex');
        this.renderTools();
    }

    // 隐藏工具箱模态框
    hideToolsModal() {
        document.getElementById('tools-modal').classList.add('hidden');
        document.getElementById('tools-modal').classList.remove('flex');
    }

    // 渲染工具列表
    renderTools() {
        const toolsList = document.getElementById('tools-list');
        
        if (this.tools.length === 0) {
            toolsList.innerHTML = `
                <div class="col-span-2 text-center text-gray-500 py-8">
                    <i class="fas fa-tools text-4xl mb-4"></i>
                    <p>暂无可用工具</p>
                </div>
            `;
            return;
        }

        toolsList.innerHTML = this.tools.map(tool => `
            <div class="border border-gray-200 rounded-lg p-4 hover:border-blue-300 hover:bg-blue-50">
                <div class="flex items-start justify-between">
                    <div class="flex-1">
                        <h4 class="font-medium text-gray-800 mb-2">
                            <i class="fas fa-wrench mr-2 text-blue-600"></i>
                            ${tool.name}
                        </h4>
                        <p class="text-sm text-gray-600 mb-3">${tool.description}</p>
                        <div class="text-xs text-gray-500">
                            <strong>参数:</strong> ${this.formatParameters(tool.parameters)}
                        </div>
                    </div>
                </div>
            </div>
        `).join('');
    }

    // 格式化参数显示
    formatParameters(parameters) {
        if (!parameters || !parameters.properties) return '无';
        
        const props = Object.keys(parameters.properties);
        return props.length > 0 ? props.join(', ') : '无';
    }

    // 显示错误消息
    showError(message) {
        this.showNotification(message, 'error');
    }

    // 显示成功消息
    showSuccess(message) {
        this.showNotification(message, 'success');
    }

    // 显示通知
    showNotification(message, type = 'info') {
        const notification = document.createElement('div');
        notification.className = `fixed top-4 right-4 px-4 py-2 rounded-lg text-white z-50 ${
            type === 'error' ? 'bg-red-600' : 
            type === 'success' ? 'bg-green-600' : 
            'bg-blue-600'
        }`;
        notification.textContent = message;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.remove();
        }, 3000);
    }

    // HTML 转义
    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

// 初始化应用
const app = new CozeStudio();
