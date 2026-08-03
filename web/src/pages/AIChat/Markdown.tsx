import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

// Markdown 渲染 AI 回复（支持 GFM：标题/列表/表格/代码块等）。
// 安全：react-markdown 默认不渲染原始 HTML，故无需额外 DOMPurify 清洗。
export default function Markdown({ content }: { content: string }) {
  return (
    <div className="md-body">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a: ({ node, ...props }) => (
            <a {...props} target="_blank" rel="noopener noreferrer" />
          ),
        }}
      >
        {content}
      </ReactMarkdown>
    </div>
  )
}
