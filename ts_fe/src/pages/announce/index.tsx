import AppLayout from "@/layouts/app-layout";
import { Box, Typography } from "@mui/material";
import Background from "@/components/background";
import { useSelector } from "react-redux";
import { RootState } from "@/store";
import { useEffect, useState } from "react";
import { getNotification } from "@/lib/notification";

type Notice = { title: string; content: string; time: string };

const LayoutPage = () => {
	const siteTitle = useSelector((state: RootState) => state.siteinfo.siteTitle);
	const [Notices, SetNotices] = useState<Notice[]>([]);
	const [HideA, SetHideA] = useState(false);
	const [HideB, SetHideB] = useState(false);

	// 전체 관리자가 보낸 공지. 10초마다 새로 받는다(최근 것이 위)
	useEffect(() => {
		const load = () =>
			getNotification()
				.then((res) => {
					const list: Notice[] = res.data?.notifications ?? [];
					SetNotices([...list].sort((a, b) => (a.time < b.time ? 1 : -1)));
				})
				.catch(() => {});
		load();
		const t = setInterval(load, 10000);
		return () => clearInterval(t);
	}, []);

	return (
		<>
			<Background></Background>
			<AppLayout>
				<Typography
					fontSize={"20px"}
					mt={"25px"}
					ml={"25px"}
					fontWeight={900}
					color={"rgb(230, 230, 230)"}
				>
					{siteTitle}
				</Typography>
				<Typography fontSize={"35px"} ml={"25px"} fontWeight={900}>
					공지
				</Typography>

				<Box width={"calc(100% - 50px)"} ml={"25px"} mt={"15px"}>
					{Notices.length === 0 ? (
						<Typography color={"rgb(160, 160, 160)"}>아직 공지가 없습니다.</Typography>
					) : (
						Notices.map((n, i) => (
							<Box
								key={i}
								bgcolor={"rgb(245, 245, 245)"}
								borderRadius={"12px"}
								p={"14px 16px"}
								mb={"10px"}
							>
								<Typography fontWeight={800} fontSize={"17px"}>
									{n.title}
								</Typography>
								<Typography fontSize={"15px"} mt={"4px"} sx={{ whiteSpace: "pre-wrap" }}>
									{n.content}
								</Typography>
								<Typography fontSize={"12px"} color={"rgb(160, 160, 160)"} mt={"6px"}>
									{(n.time || "").slice(11, 16)}
								</Typography>
							</Box>
						))
					)}
				</Box>

				{HideA && HideB ? null : (
					<Typography fontSize={"28px"} ml={"25px"} mt={"30px"} fontWeight={900}>
						부스 배치도
					</Typography>
				)}

				<Box
					width={"calc(100% - 50px)"}
					ml={"25px"}
					sx={{
						display: "flex",
						flexDirection: "column",
						gap: "20px",
						mt: "20px",
						mb: "50px",
					}}
				>
					{HideA ? null : (
						<Box>
							<Typography variant='h6' fontWeight={800} mb={2} color='rgb(50, 50, 50)'>
								A타임 배치도
							</Typography>
							<Box
								component='img'
								src='/images/layout-a.png'
								alt='A타임 부스 배치도'
								onError={() => SetHideA(true)}
								sx={{
									width: "100%",
									borderRadius: "10px",
									bgcolor: "rgb(240, 240, 240)",
								}}
							/>
						</Box>
					)}

					{HideB ? null : (
						<Box>
							<Typography variant='h6' fontWeight={800} mb={2} color='rgb(50, 50, 50)'>
								B타임 배치도
							</Typography>
							<Box
								component='img'
								src='/images/layout-b.jpg'
								alt='B타임 부스 배치도'
								onError={() => SetHideB(true)}
								sx={{
									width: "100%",
									borderRadius: "10px",
									bgcolor: "rgb(240, 240, 240)",
								}}
							/>
						</Box>
					)}
				</Box>
			</AppLayout>
		</>
	);
};

export default LayoutPage;
