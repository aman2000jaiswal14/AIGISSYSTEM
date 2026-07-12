import React from 'react';
import { MessageSquare, Upload, Database, Send } from 'lucide-react';

export function SidebarRight({
  isCollapsed,
  documents,
  chatMessages,
  chatInput,
  setChatInput,
  handleChatSubmit,
  handleDocUpload,
  isUploading
}) {
  return (
    <section className={`side-panel right glass-panel ${isCollapsed ? 'collapsed' : ''}`}>
      <div className="panel-header">
        <h2><MessageSquare size={14} style={{ color: 'var(--accent-cyan)' }} /> Local AI Assistant</h2>
        <span style={{ fontSize: '0.7rem', color: 'var(--text-secondary)' }}>RAG</span>
      </div>

      <div className="panel-content">
        {/* Document Ingester — compact, shrinkable */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', flexShrink: 0 }}>
          <div style={{ fontSize: '0.65rem', textTransform: 'uppercase', color: 'var(--text-secondary)', fontWeight: '600' }}>
            Knowledge base
          </div>
          
          <label className="document-upload-box">
            <input 
              type="file" 
              style={{ display: 'none' }} 
              onChange={handleDocUpload}
              disabled={isUploading}
            />
            <Upload size={16} style={{ color: 'var(--accent-cyan)', margin: '0 auto 4px' }} />
            <div style={{ fontSize: '0.75rem', fontWeight: '500', color: '#fff' }}>
              {isUploading ? 'Chunking & Indexing...' : 'Upload Tactical PDF / SOP'}
            </div>
            <div style={{ fontSize: '0.6rem', color: 'var(--text-muted)' }}>
              Indexes locally in Qdrant (Port: 7470)
            </div>
          </label>

          {/* Uploaded Documents List */}
          {documents.length > 0 && (
            <div className="uploaded-docs-list">
              {documents.map(doc => (
                <div key={doc.id} className="doc-list-item">
                  <div className="doc-name">{doc.file_name}</div>
                  <Database size={10} style={{ color: 'var(--accent-neon)' }} />
                </div>
              ))}
            </div>
          )}
        </div>

        {/* RAG Chat Assistant — flex-grow to fill remaining space */}
        <div style={{ display: 'flex', flexDirection: 'column', flex: 1, gap: '8px', borderTop: '1px solid var(--border-subtle)', paddingTop: '10px', minHeight: 0 }}>
          <div style={{ fontSize: '0.65rem', textTransform: 'uppercase', color: 'var(--text-secondary)', fontWeight: '600', flexShrink: 0 }}>
            Secure Chat
          </div>

          <div className="ai-messages-container">
            {chatMessages.map((msg, idx) => (
              <div key={idx} className={`chat-bubble ${msg.role}`}>
                <div>{msg.text}</div>
                {msg.sources && msg.sources.length > 0 && (
                  <div className="chat-sources">
                    Sources: {msg.sources.join(', ')}
                  </div>
                )}
              </div>
            ))}
          </div>

          <form onSubmit={handleChatSubmit} className="chat-input-row">
            <input 
              type="text" 
              className="chat-input"
              placeholder="Ask documents (e.g. coordinates)..."
              value={chatInput}
              onChange={(e) => setChatInput(e.target.value)}
            />
            <button type="submit" className="c2-btn primary" style={{ padding: '6px 10px' }}>
              <Send size={12} />
            </button>
          </form>
        </div>
      </div>
    </section>
  );
}
