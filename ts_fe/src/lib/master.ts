import axios from "axios";

export async function getMasterInfo() {
  const res = await fetch("/api/master");
  if (!res.ok) throw new Error("Failed to fetch master info");
  return res.json();
}

// 사이트 설정 저장(전체 관리자 비밀번호 필요)
export async function updateMasterInfo(
  data: { sitename: string; projectname: string; year: number },
  masterPassword: string
) {
  const res = await fetch("/api/master", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Master-Password": masterPassword },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw new Error("Failed to update master info");
  return res.json();
}

// ---- 전체 관리자 API (모두 X-Master-Password 필요) ----
const h = (pw: string) => ({ headers: { "X-Master-Password": pw } });

export const masterCheck = (pw: string) => axios.post("/api/admin/check", {}, h(pw));
export const adminBooths = (pw: string) => axios.get("/api/admin/booths", h(pw));
export const adminScores = (pw: string) => axios.get("/api/admin/scores", h(pw));
export const adminResetScores = (pw: string) => axios.post("/api/admin/reset", {}, h(pw));
export const adminAddBoothCode = (pw: string, code: string) =>
  axios.post("/api/makeboothuser", { password: code }, h(pw));
export const adminDeleteBoothCode = (pw: string, bid: string) =>
  axios.delete(`/api/boothuser/${bid}`, h(pw));
export const adminDeleteBooth = (pw: string, bid: string) =>
  axios.delete(`/api/booth/${bid}`, h(pw));
export const adminSendNotice = (pw: string, title: string, content: string) =>
  axios.post("/api/notification/make", { title, content }, h(pw));
