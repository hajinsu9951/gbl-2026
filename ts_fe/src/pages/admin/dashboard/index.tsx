import withAdminAuth from "@/utils/withAdminAuth";
import Background from "@/components/background";
import { Box, Button, Chip, Divider, Typography } from "@mui/material";
import { useDispatch, useSelector } from "react-redux";
import { logout } from "@/store/adminauth-slice";
import { useRouter } from "next/router";
import { RootState } from "@/store";
import { changeComplexity, getBooth } from "@/lib/booth";
import useElementHeight from "@/hooks/useElementHeight";
import { useEffect, useState } from "react";

const DashboardPage = () => {
	const dispatch = useDispatch();
	const router = useRouter();
	const AdminAuthState = useSelector((state: RootState) => state.adminauth);
	const siteTitle = useSelector((state: RootState) => state.siteinfo.siteTitle);
	const element_height_ref = useElementHeight();
	const [Booth, SetBooth] = useState<any>(null);

	const refresh = () => {
		if (!AdminAuthState.bid) return;
		getBooth(AdminAuthState.bid)
			.then((res) => SetBooth(res.data))
			.catch(() => SetBooth(null));
	};

	useEffect(() => {
		refresh();
		const t = setInterval(refresh, 5000);
		return () => clearInterval(t);
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, [AdminAuthState.bid]);

	const problemCount = Booth?.problem_order?.length ?? 0;

	const setStatus = (v: number) => {
		changeComplexity(AdminAuthState.bid, v)
			.then(() => {
				refresh();
				alert("변경되었습니다.");
			})
			.catch(() => alert("바꾸지 못했습니다. 다시 해 주세요."));
	};

	return (
		<Box ref={element_height_ref} overflow={"scroll"}>
			<Background></Background>
			<Typography
				fontSize={"20px"}
				mt={"25px"}
				ml={"25px"}
				fontWeight={900}
				color={"rgb(230, 230, 230)"}
			>
				{siteTitle}
			</Typography>
			<Typography fontWeight={900} variant='h4' ml={"25px"}>
				부스관리
			</Typography>

			{Booth ? (
				<Box
					mx={"20px"}
					mt={"15px"}
					p={"16px 18px"}
					borderRadius={"12px"}
					bgcolor={"rgb(245, 245, 245)"}
				>
					<Typography fontWeight={800} fontSize={"18px"}>
						{Booth.name}
					</Typography>
					<Typography fontSize={"14px"} color={"rgb(100, 100, 100)"} mt={"4px"}>
						{Booth.part} · {Booth.time_slot}타임 · 체험자 {Booth.participants ?? 0}명 · 문제{" "}
						{problemCount}개 ·{" "}
						<b style={{ color: Booth.complexity === 0 ? "rgb(0, 100, 255)" : "rgb(255, 68, 0)" }}>
							{Booth.complexity === 0 ? "체험 가능" : "체험 진행중"}
						</b>
					</Typography>
				</Box>
			) : null}

			<Divider
				sx={{
					mt: "20px",
					mb: "10px",
					width: "calc(100% - 40px)",
					mx: "20px",
				}}
			>
				<Chip label='참가자 추가' />
			</Divider>
			<Typography fontWeight={500} variant='body1' ml={"25px"}>
				아래 버튼을 눌러 부스 참가자의
				<br />
				QR코드를 찍어주세요. (카메라가 없으면 이름으로 추가)
			</Typography>

			<Button
				variant='contained'
				color='inherit'
				disableElevation
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					height: "50px",
				}}
				onClick={() => {
					router.push("/admin/adduser");
				}}
			>
				참가자 추가하기
			</Button>
			<Divider
				sx={{
					mt: "20px",
					mb: "10px",
					width: "calc(100% - 40px)",
					mx: "20px",
				}}
			>
				<Chip label='문제 수정' />
			</Divider>
			<Typography fontWeight={500} variant='body1' ml={"25px"}>
				아래 버튼을 눌러 부스 참가자들에게 보여질 문제를 수정하세요.
				<br />
				{problemCount === 0 ? "(아직 문제가 없습니다. 처음 1회는 꼭 저장해 주세요.)" : `(지금 문제 ${problemCount}개)`}
			</Typography>
			<Button
				variant='contained'
				disableElevation
				color='inherit'
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					height: "50px",
				}}
				onClick={() => {
					router.push("/admin/editproblem");
				}}
			>
				문제 수정하기
			</Button>
			<Button
				variant='contained'
				disableElevation
				color='inherit'
				disabled={problemCount === 0}
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					height: "50px",
				}}
				onClick={() => {
					router.push(`/problem/${AdminAuthState.bid}`);
				}}
			>
				문제 보기
			</Button>
			<Divider
				sx={{
					mt: "20px",
					mb: "10px",
					width: "calc(100% - 40px)",
					mx: "20px",
				}}
			>
				<Chip label='상태바꾸기' />
			</Divider>
			<Typography fontWeight={500} variant='body1' ml={"25px"}>
				부스 목록에 보이는 상태를 바꿉니다.
			</Typography>
			<Button
				variant='contained'
				disableElevation
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					height: "50px",
					color: "white",
				}}
				onClick={() => setStatus(0)}
			>
				원활로 바꾸기
			</Button>
			<Button
				variant='contained'
				disableElevation
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					height: "50px",
					color: "white",
				}}
				onClick={() => setStatus(1)}
			>
				체험중으로 바꾸기
			</Button>

			<Divider
				sx={{
					mt: "20px",
					mb: "10px",
					width: "calc(100% - 40px)",
					mx: "20px",
				}}
			>
				<Chip label='로그아웃' />
			</Divider>
			<Typography fontWeight={500} variant='body1' ml={"25px"}>
				로그아웃
			</Typography>

			<Button
				variant='contained'
				disableElevation
				sx={{
					mx: "20px",
					width: "calc(100% - 40px)",
					mt: "10px",
					mb: "40px",
					height: "50px",
					color: "white",
				}}
				onClick={() => {
					dispatch(logout());
					localStorage.removeItem("adminauth");
					router.push("/booth");
				}}
			>
				로그아웃
			</Button>
		</Box>
	);
};

export default withAdminAuth(DashboardPage);
