

// --- LLM Model Interfaces --- (Define and Export Here)
export type ModelType = "llm" | "embedding" | "rerank";

// Updated ModelManager interface based on response.ModelManagerResponse
export interface ModelManager {
  ID: number; // Updated to string based on Go struct
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt: string;
  name: string;
  displayName: string;
  status: number;
  modelType: ModelType;
  baseUrl: string;
  provider: string;
  multiplier: number;
}
