export interface QuizOptions {
  domains?: string
  count: string
  time: string
  difficulty?: string
  version: string
}

export async function runQuiz(_options: QuizOptions): Promise<void> {}
