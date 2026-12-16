import axios from "axios";

interface ProblemsType {
	pdf_url: string;
	file_type: string;
	question: string;
	answer: string;
	score: number;
}

export const makeProblems = (bid: string, problems: ProblemsType[]) => {
	// 원본을 건드리지 않게 복사한다(저장을 두 번 눌러도 '(동영상)'이 두 번 붙지 않게)
	const pdata: ProblemsType[] = problems.map((p) => {
		const q = p.question.replace(/\(동영상\)$/, "");
		return {
			...p,
			question: p.file_type === "동영상" && q !== "" ? q + "(동영상)" : q,
		};
	});
	const res = axios.post("/api/problem/make/" + bid, {
		problems: pdata,
	});
	return res;
};

// 운영자가 문제를 고칠 때 지금 저장된 문제(정답 포함)를 불러온다. 부스 비밀번호가 필요하다.
export const getProblemsForEdit = (bid: string, boothPassword: string) => {
	const res = axios.get(`/api/problem/${bid}?with_answer=1`, {
		headers: { "X-Booth-Password": boothPassword },
	});
	return res;
};
