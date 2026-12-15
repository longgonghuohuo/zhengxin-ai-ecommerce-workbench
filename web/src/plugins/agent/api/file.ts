import { apiClient, ApiResponse } from "./api-base";
import * as qiniu from "qiniu-js";

// Define the interface for the token response data
export interface UploadTokenResponseData {
  token: string;
  domain: string;
}

const fileApiBase = "/fileUploadAndDownload"; // Base path from Go router

/**
 * Get an upload token from the backend for direct Qiniu uploads.
 * Corresponds to /fileUploadAndDownload/getUploadToken
 */
export const getUploadToken = async (): Promise<UploadTokenResponseData> => {
  try {
    // 使用正确的API路径，不需要/client前缀
    const response = (await apiClient.get<ApiResponse<UploadTokenResponseData>>(
      `${fileApiBase}/getUploadToken`
    )) as unknown as ApiResponse<UploadTokenResponseData>;
    if (response.code === 0 && response.data) {
      return response.data;
    } else {
      throw new Error(response.msg || "Failed to get upload token");
    }
  } catch (error) {
    console.error("API Error (getUploadToken):", error);
    throw error;
  }
};

/**
 * Generate a unique filename with timestamp to avoid naming conflicts
 * @param originalName The original filename
 * @returns A unique filename with timestamp
 */
const generateUniqueFilename = (originalName: string): string => {
  const timestamp = Date.now();
  const randomSuffix = Math.random().toString(36).substring(2, 8);
  const lastDotIndex = originalName.lastIndexOf('.');

  if (lastDotIndex === -1) {
    // No extension
    return `${originalName}_${timestamp}_${randomSuffix}`;
  }

  const nameWithoutExt = originalName.substring(0, lastDotIndex);
  const extension = originalName.substring(lastDotIndex);
  return `${nameWithoutExt}_${timestamp}_${randomSuffix}${extension}`;
};

// Export for testing purposes
export { generateUniqueFilename };

/**
 * Uploads a file directly to Qiniu using qiniu-js.
 * Fetches the upload token from the backend.
 * @param file The File object to upload.
 * @param prefix Optional prefix (directory path) for the file in Qiniu.
 * @param onProgress Optional callback function for upload progress updates (receives percentage 0-100).
 * @returns A promise that resolves with the final URL of the uploaded file.
 */
export const uploadFileDirectlyToQiniu = (
  file: File,
  prefix?: string,
  onProgress?: (percent: number) => void
): Promise<string> => {
  return new Promise((resolve, reject) => {
    // 1. Get upload token and domain
    getUploadToken()
      .then(({ token, domain }) => {
        // 2. Generate unique filename to avoid conflicts
        const uniqueFilename = generateUniqueFilename(file.name);

        // 3. Configure Qiniu upload with unique filename
        const key = prefix
          ? `${prefix.replace(/\/$/, "")}/${uniqueFilename}`
          : uniqueFilename; // Ensure prefix doesn't end with /

        const config = {
          useCdnDomain: true, // Use the CDN domain provided
          // region: qiniu.region.z0 // Example: Specify region if needed (e.g., z0, z1, z2, na0, as0)
          // You might need to determine the correct region based on your bucket
        };
        const putExtra = {
          fname: file.name, // Keep original filename in metadata
          params: {}, // Optional custom variables
          mimeType: file.type ? file.type : undefined, // Specify mime type if available
        };

        // 4. Start the upload and handle observable
        const observable = qiniu.upload(file, key, token, putExtra, config);

        const subscription = observable.subscribe({
          next(res) {
            // Update progress
            onProgress?.(res.total.percent);
          },
          error(err) {
            // Handle error
            console.error("Qiniu Upload Error:", err);
            subscription.unsubscribe(); // Clean up subscription
            reject(new Error(`Qiniu upload failed: ${err.message || err}`));
          },
          complete(res) {
            // Handle completion
            const finalUrl = `${/^(http:|https:)/.test(domain) ? "" : "http://"}${domain}/${res.key}`; // Construct final URL
            subscription.unsubscribe(); // Clean up subscription
            resolve(finalUrl);
          },
        });
      })
      .catch((error) => {
        // Handle errors from getUploadToken or initial setup
        console.error("API Error (uploadFileDirectlyToQiniu):", error);
        reject(
          error instanceof Error
            ? error
            : new Error("Failed to initiate direct upload")
        );
      });
  });
};
