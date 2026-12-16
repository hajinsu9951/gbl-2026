import axios from "axios";

interface makeBoothType {
	bid: string;
	name: string;
	description: string;
	video_url: string;
	thumbnail_url: string;
	poster_url: string;
	part: string;
	boothName: string;
	boothDescription: string;
	boothField: string;
	peopleNumber: string;
	youtubeLink: string;
	time_slot: string;
}

export const makeBooth = (boothInfo: makeBoothType) => {
	const res = axios.post("/api/booth/make", boothInfo);
	return res;
};

export const getBooths = () => {
	const res = axios.get("/api/booth");
	return res;
};

export const getBooth = (bid: string) => {
	const res = axios.get(`/api/booth/${bid}`);
	return res;
};

export const addUser = (uid: string, bid: string) => {
	const res = axios.post(`/api/booth/adduser`, {
		uid: uid,
		bid: bid,
	});
	return res;
};

export const getCheck = (uid: string, bid: string) => {
	const res = axios.post("/api/booth/check", {
		uid: uid,
		bid: bid,
	});
	return res;
};

export const changeComplexity = (bid: string, complexity: number) => {
	const res = axios.patch("/api/booth/complexity", {
		bid: bid,
		complexity: complexity,
	});
	return res;
};

// 점수 지급. 점수 크기는 서버가 정한다(qr: 운영자 QR 확인 100점, view: 소개 화면 20초 10점). 부스마다 한 번만.
export const addScore = (uid: string, bid: string, type: "qr" | "view") => {
	const res = axios.post("/api/booth/addscore", {
		uid: uid,
		bid: bid,
		type: type,
	});
	return res;
};

// 가입한 참여자 목록(운영자가 카메라 없이 이름으로 추가할 때)
export const getUsers = () => {
	const res = axios.get("/api/users");
	return res;
};
