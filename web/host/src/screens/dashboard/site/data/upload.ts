import { ApiError } from "@/lib/api";

// Like the photo uploader, send the File itself. The JSON client would send {}.
export function upload(url: string, file: File) {
  return new Promise<void>((resolve, reject) => {
    const request = new XMLHttpRequest();
    request.open("PUT", url);
    request.setRequestHeader("X-SH-CSRF", "1");
    request.setRequestHeader("Content-Type", file.type || "application/octet-stream");
    request.responseType = "json";
    request.onload = () => {
      if (request.status >= 200 && request.status < 300) return resolve();
      reject(new ApiError(request.status, request.response?.code || "error", request.response?.fix || "That did not work. Try again."));
    };
    request.onerror = () => reject(new Error("The upload stopped. Check your connection and try again."));
    request.send(file);
  });
}
