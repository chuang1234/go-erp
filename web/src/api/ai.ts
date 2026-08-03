import request from './request'

// NlqResult 智能问数返回结构（对应后端 nlq.AskResult）。
export interface NlqResult {
  question: string
  templateId: string
  sql: string
  columns: string[]
  rows: Array<Record<string, unknown>>
  answer: string
  note?: string
}

// ChatTurn 单轮对话（多轮上下文），角色须为 user / assistant。
export interface ChatTurn {
  role: 'user' | 'assistant'
  content: string
}

// askAI 向本地 Ollama 驱动的智能问数接口提问，返回查询结果与分析结论。
// history 为历史对话（最多最近 20 轮），用于维持多轮上下文（含持久化记录）。
// 模型生成 SQL + 汇总可能较慢，单独把超时放宽到 2 分钟（全局仍为 15s）。
export function askAI(question: string, history?: ChatTurn[]) {
  return request.post<any, { data: NlqResult }>('/nlq', { question, history: history ?? [] }, { timeout: 1200000 })
}
