/**
 * Types for API responses and requests
 */
export interface ChatResponse {
  id: string;
  text: string;
  artifacts?: Array<{
    type: string;
    content: string;
  }>;
  streamComplete?: boolean;
}
