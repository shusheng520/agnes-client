import { useState, useEffect, useRef } from 'react';
import { ListModels, Chat } from '../../wailsjs/go/main/App';
import { main } from '../../wailsjs/go/models';

interface Message {
    role: 'user' | 'assistant' | 'system' | 'typing';
    content: string;
}

export default function ChatPage() {
    const [models, setModels] = useState<main.ModelInfo[]>([]);
    const [selectedModel, setSelectedModel] = useState('agnes-2.5-flash');
    const [messages, setMessages] = useState<Message[]>([
        { role: 'system', content: '你好！我是 Agnes Client，有什么可以帮你的？' }
    ]);
    const [input, setInput] = useState('');
    const [sending, setSending] = useState(false);
    const chatRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        ListModels().then(ms => {
            setModels(ms);
            if (ms.length > 0) setSelectedModel(ms[0].id);
        }).catch(() => {});
    }, []);

    useEffect(() => {
        if (chatRef.current) {
            chatRef.current.scrollTop = chatRef.current.scrollHeight;
        }
    }, [messages]);

    async function sendMessage() {
        if (!input.trim() || sending) return;
        const msg = input.trim();
        setInput('');
        setSending(true);
        setMessages(prev => [...prev, { role: 'user', content: msg }, { role: 'typing', content: '' }]);

        try {
            const result = await Chat(selectedModel, msg);
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: result });
                return next;
            });
        } catch (e: any) {
            setMessages(prev => {
                const next = [...prev];
                next.pop();
                next.push({ role: 'assistant', content: '错误: ' + e.message });
                return next;
            });
        } finally {
            setSending(false);
        }
    }

    function handleKeyDown(e: React.KeyboardEvent) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    }

    return (
        <div className="page chat-page">
            <div className="chat-header">
                <h1 className="page-title">聊天</h1>
                <select
                    className="model-select"
                    value={selectedModel}
                    onChange={e => setSelectedModel(e.target.value)}
                >
                    {models.map(m => (
                        <option key={m.id} value={m.id}>{m.id}</option>
                    ))}
                </select>
            </div>

            <div className="chat-messages" ref={chatRef}>
                {messages.map((msg, i) => (
                    <div key={i} className={`chat-msg ${msg.role}`}>
                        <div className="msg-avatar">
                            {msg.role === 'user' ? 'U' : msg.role === 'assistant' ? 'A' : ''}
                        </div>
                        <div className="msg-bubble">
                            {msg.role === 'typing' ? (
                                <span className="typing-dots"><span>.</span><span>.</span><span>.</span></span>
                            ) : msg.content}
                        </div>
                    </div>
                ))}
            </div>

            <div className="chat-input">
                <input
                    value={input}
                    onChange={e => setInput(e.target.value)}
                    onKeyDown={handleKeyDown}
                    placeholder="输入消息..."
                    disabled={sending}
                />
                <button className="btn btn-primary" onClick={sendMessage} disabled={sending || !input.trim()}>
                    {sending ? '发送中...' : '发送'}
                </button>
            </div>
        </div>
    );
}
