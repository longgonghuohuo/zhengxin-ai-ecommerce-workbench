/**
 * Chat utilities for handling streaming responses and SSE parsing
 */

export interface SSEEvent {
  event?: string;
  data?: string;
  id?: string;
  retry?: number;
}

export interface StreamOptions {
  readableStream: ReadableStream<Uint8Array>;
  signal?: AbortSignal;
  onError?: (error: Error) => void;
}

/**
 * Parse Server-Sent Events (SSE) from a ReadableStream
 * This is a replacement for @ant-design/x's XStream
 *
 * @param options - Stream configuration options
 * @returns Async generator yielding SSE events
 */
export async function* parseSSEStream(
  options: StreamOptions
): AsyncGenerator<SSEEvent, void, unknown> {
  const { readableStream, signal, onError } = options;
  const decoder = new TextDecoder("utf-8");
  const reader = readableStream.getReader();

  let buffer = "";
  let currentEvent: Partial<SSEEvent> = {};

  try {
    while (true) {
      // Check if aborted
      if (signal?.aborted) {
        throw new DOMException("Stream aborted", "AbortError");
      }

      const { done, value } = await reader.read();

      if (done) {
        // Process any remaining data in buffer
        if (buffer.trim()) {
          const event = processBuffer(buffer + "\n\n", currentEvent);
          if (event && (event.data || event.event)) {
            yield event;
          }
        }
        break;
      }

      // Decode chunk and add to buffer
      buffer += decoder.decode(value, { stream: true });

      // Process complete events from buffer
      let newlineIndex;
      while ((newlineIndex = buffer.indexOf("\n\n")) !== -1) {
        const chunk = buffer.slice(0, newlineIndex);
        buffer = buffer.slice(newlineIndex + 2);

        const event = processBuffer(chunk + "\n\n", currentEvent);
        if (event && (event.data || event.event)) {
          yield event;
          currentEvent = {}; // Reset for next event
        }
      }
    }
  } catch (error) {
    if (onError) {
      onError(error as Error);
    } else {
      console.error("SSE Stream Error:", error);
    }
    throw error;
  } finally {
    reader.releaseLock();
  }
}

/**
 * Process a buffer chunk into an SSE event
 */
function processBuffer(
  chunk: string,
  currentEvent: Partial<SSEEvent>
): SSEEvent | null {
  const lines = chunk.split("\n");

  for (const line of lines) {
    if (line.trim() === "") {
      // Empty line signals end of event
      if (Object.keys(currentEvent).length > 0) {
        return { ...currentEvent } as SSEEvent;
      }
      continue;
    }

    // Skip comments
    if (line.startsWith(":")) {
      continue;
    }

    // Parse field
    const colonIndex = line.indexOf(":");
    if (colonIndex === -1) {
      // Line contains only field name, treat as field with empty value
      const field = line.trim();
      processField(field, "", currentEvent);
    } else {
      const field = line.slice(0, colonIndex).trim();
      let value = line.slice(colonIndex + 1);
      // Remove single leading space if present (SSE spec)
      if (value.startsWith(" ")) {
        value = value.slice(1);
      }
      processField(field, value, currentEvent);
    }
  }

  // Return event if we have data
  if (Object.keys(currentEvent).length > 0) {
    return { ...currentEvent } as SSEEvent;
  }

  return null;
}

/**
 * Process a field-value pair into the current event
 */
function processField(
  field: string,
  value: string,
  event: Partial<SSEEvent>
): void {
  switch (field) {
    case "event":
      event.event = value;
      break;

    case "data":
      // Append data with newline if data already exists
      if (event.data) {
        event.data += "\n" + value;
      } else {
        event.data = value;
      }
      break;

    case "id":
      event.id = value;
      break;

    case "retry":
      const retryTime = parseInt(value, 10);
      if (!isNaN(retryTime)) {
        event.retry = retryTime;
      }
      break;

    // Ignore unknown fields
    default:
      break;
  }
}

/**
 * Wrapper function that mimics XStream interface for easier migration
 */
export function createSSEStream(options: {
  readableStream: ReadableStream<Uint8Array>;
}) {
  return parseSSEStream({
    readableStream: options.readableStream,
  });
}

/**
 * Utility to handle SSE parsing errors gracefully
 */
export function handleSSEError(error: unknown): string {
  if (error instanceof DOMException && error.name === "AbortError") {
    return "Stream was aborted";
  }

  if (error instanceof Error) {
    return error.message;
  }

  return "Unknown streaming error occurred";
}

/**
 * Safely parse JSON from SSE data field
 */
export function parseSSEData<T = any>(data: string | undefined): T | null {
  if (!data || !data.trim()) {
    return null;
  }

  try {
    return JSON.parse(data);
  } catch {
    // If JSON parsing fails, return the raw string as-is
    return data as any;
  }
}

/**
 * Create a timeout wrapper for SSE streams
 */
export async function* withTimeout<T>(
  generator: AsyncGenerator<T>,
  timeoutMs: number = 30000
): AsyncGenerator<T> {
  let lastActivity = Date.now();

  const checkTimeout = () => {
    if (Date.now() - lastActivity > timeoutMs) {
      throw new Error(`Stream timeout: No data received for ${timeoutMs}ms`);
    }
  };

  for await (const value of generator) {
    checkTimeout();
    lastActivity = Date.now();
    yield value;
  }
}
