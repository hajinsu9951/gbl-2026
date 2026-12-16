import useElementHeight from "@/hooks/useElementHeight";
import withAdminAuth from "@/utils/withAdminAuth";
import { Box, Button, Fade, InputBase, Typography } from "@mui/material";
import { QrScanner } from "@yudiel/react-qr-scanner";
import { useRouter } from "next/router";
import { useEffect, useState } from "react";
import { CircularProgress } from "@mui/material";
import Stack from "@mui/material/Stack";
import LogoImage from "@/assets/img/logo.svg";
import Image from "next/image";
import { addUser, changeComplexity, addScore, getUsers } from "@/lib/booth";
import { useSelector } from "react-redux";
import { RootState } from "@/store";
import LoadingPage from "@/components/loading";

const ScannedComponent = ({ data, onCancel }: { data: any; onCancel: () => void }) => {
	const object_height_ref1 = useElementHeight();
	const router = useRouter();
	const AdminAuthState = useSelector((state: RootState) => state.adminauth);
	const [loading, Setloading] = useState({
		is_loading: false,
		msg: "",
	});
	return (
		<>
			{loading.is_loading ? (
				<LoadingPage msg={loading.msg}></LoadingPage>
			) : null}
			<Fade in={true} timeout={100}>
				<Stack
					width={"100%"}
					ref={object_height_ref1}
					bgcolor={"white"}
					zIndex={30}
					position={"absolute"}
					top={0}
					left={0}
					sx={{
						backdropFilter: "opacity:1",
					}}
					alignItems={"center"}
					justifyContent={"center"}
					gap={"50px"}
				>
					<Stack position={"absolute"} top={"50px"} width={"calc(100% - 50px)"}>
						<Image src={LogoImage} alt='Logo' width={50} height={50}></Image>

						<Typography
							variant='h5'
							fontWeight={800}
							mt={"30px"}
							color={"#ffa600"}
						>
							{data.name}
						</Typography>
						<Typography variant='h5' fontWeight={800} mb={"10px"}>
							사용자를 부스체험자로
							<br />
							추가시키겠습니까?
						</Typography>
						<Typography
							variant='subtitle2'
							fontWeight={600}
							color={"rgb(100, 100, 100)"}
						>
							부스체험자로 등록될 경우,
							<br />
							주어진 문제를 풀고 점수를 받을 수 있습니다.
						</Typography>
					</Stack>
					<Stack
						width={"calc(100% - 50px)"}
						direction={"row"}
						position={"absolute"}
						bottom={"20px"}
						height={"50px"}
						gap={"15px"}
					>
						<Button
							fullWidth
							sx={{
								bgcolor: "rgb(240, 240, 240)",
								borderRadius: "10px",
								fontSize: "16px",
								"&:hover": {
									bgcolor: "rgb(240, 240, 240)",
								},
								fontWeight: "900",
							}}
							disableRipple
							onClick={onCancel}
						>
							취소하기
						</Button>
						<Button
							fullWidth
							disableRipple
							variant='contained'
							color='primary'
							disableElevation
							sx={{
								borderRadius: "10px",
								color: "white",
								fontSize: "16px",
								fontWeight: "900",
							}}
							onClick={() => {
								Setloading({
									...loading,
									is_loading: true,
									msg: "부스 참가자 추가중",
								});
								
								let already = false;
								addUser(data.uid, AdminAuthState.bid)
									.then((res) => {
										already = !!res.data?.already;
										return changeComplexity(AdminAuthState.bid, 1);
									})
									.then(() =>
										// QR 확인 점수 100점(부스마다 한 번). 이미 받았으면 409가 오는데 오류로 보지 않는다.
										addScore(data.uid, AdminAuthState.bid, "qr").then(
											(r) => r.data?.score ?? 0,
											(e) => {
												if (e?.response?.status === 409) return 0;
												throw e;
											}
										)
									)
									.then((points: number) => {
										alert(
											already || points === 0
												? `${data.name} 님은 이미 이 부스 체험자입니다.`
												: `${data.name} 님을 체험자로 추가했습니다. (+${points}점)`
										);
										router.push("/admin/dashboard");
									})
									.catch((error) => {
										console.error("Error:", error);
										Setloading({ is_loading: false, msg: "" });
										alert(
											"오류가 발생했습니다. " +
												(error?.response?.data?.error || "")
										);
									});
							}}
						>
							추가하기
						</Button>
					</Stack>
				</Stack>
			</Fade>
		</>
	);
};

const AddUserPage = () => {
	const vf = () => {
		return null;
	};
	const [QrData, SetQrData] = useState({
		disabled: true,
		data: {
			is_scanned: false,
			name: "",
			uid: "",
		},
	});
	const router = useRouter();
	const object_height_ref = useElementHeight();

	const onDecode = (result: string) => {
		try {
			const QRvalue: typeof QrData.data = JSON.parse(decodeURI(result));
			if (!QRvalue?.uid) return;
			SetQrData({
				...QrData,
				disabled: true,
				data: { ...QRvalue, is_scanned: true },
			});
		} catch (e) {
			// GBL 참여자 QR이 아닌 코드는 무시한다
		}
	};

	// 카메라 없이 이름으로 추가하기
	const [ShowList, SetShowList] = useState(false);
	const [Users, SetUsers] = useState<{ uid: string; name: string }[]>([]);
	const [Keyword, SetKeyword] = useState("");
	const openList = () => {
		SetShowList(true);
		getUsers()
			.then((res) => SetUsers(res.data?.users ?? []))
			.catch(() => SetUsers([]));
	};
	const pickUser = (u: { uid: string; name: string }) => {
		SetShowList(false);
		SetQrData({
			...QrData,
			disabled: true,
			data: { uid: u.uid, name: u.name, is_scanned: true },
		});
	};

	useEffect(() => {
		SetQrData({
			...QrData,
			disabled: false,
		});
	}, []);

	return (
		<>
			{QrData.data.is_scanned ? (
				<ScannedComponent
					data={QrData.data}
					onCancel={() =>
						// 같은 주소로 다시 가면 화면이 그대로 남으므로, 고른 참여자만 지우고 QR 화면으로 돌아간다
						SetQrData({ disabled: false, data: { is_scanned: false, name: "", uid: "" } })
					}
				></ScannedComponent>
			) : null}

			<Box ref={object_height_ref}>
				<Box
					position={"absolute"}
					zIndex={10}
					width={"calc(100% - 150px)"}
					ml={"50px"}
					px={"30px"}
					py={"20px"}
					bgcolor={"rgb(240, 240, 240)"}
					borderRadius={"10px"}
					mt={"20px"}
				>
					<Typography variant='body1' color='initial' textAlign={"center"}>
						체험자의 QR코드를 인식시켜주세요.
					</Typography>
				</Box>
				{!QrData.disabled ? (
					<QrScanner
						containerStyle={{
							height: "100%",
							padding: "0px",
						}}
						videoStyle={{
							objectFit: "cover",
						}}
						viewFinder={vf}
						onDecode={onDecode}
						onError={(error) => console.log(error?.message)}
					/>
				) : (
					<Stack
						sx={{
							height: "100%",
							alignItems: "center",
							justifyContent: "center",
						}}
						gap={"10px"}
					>
						<CircularProgress></CircularProgress>
						<Typography variant='body1' color='initial'>
							카메라 로딩중
						</Typography>
					</Stack>
				)}

				{ShowList ? (
					<Stack
						position={"absolute"}
						zIndex={15}
						top={0}
						left={0}
						width={"100%"}
						height={"100%"}
						bgcolor={"white"}
						px={"25px"}
						pt={"25px"}
						boxSizing={"border-box"}
						gap={"10px"}
					>
						<Typography variant='h5' fontWeight={800}>
							이름으로 추가하기
						</Typography>
						<InputBase
							autoFocus
							placeholder='이름을 입력하세요.'
							value={Keyword}
							onChange={(e) => SetKeyword(e.target.value)}
							sx={{ bgcolor: "rgb(240, 240, 240)", borderRadius: "10px", p: "10px 16px" }}
						/>
						<Box overflow={"auto"} flex={1} pb={"90px"}>
							{Users.filter((u) => (u.name || "").includes(Keyword)).map((u) => (
								<Button
									key={u.uid}
									fullWidth
									onClick={() => pickUser(u)}
									sx={{
										justifyContent: "flex-start",
										bgcolor: "rgb(248, 248, 248)",
										mb: "8px",
										borderRadius: "10px",
										height: "48px",
										fontSize: "16px",
										fontWeight: 700,
										color: "rgb(40, 40, 40)",
									}}
								>
									{u.name}
								</Button>
							))}
							{Users.length === 0 ? (
								<Typography color={"rgb(150, 150, 150)"} mt={"20px"} textAlign={"center"}>
									아직 가입한 참여자가 없습니다.
								</Typography>
							) : null}
						</Box>
					</Stack>
				) : null}

				{/* 확인 화면이 떠 있을 때는 아래 줄을 숨긴다(추가하기·취소하기 버튼을 가리지 않게) */}
				{QrData.data.is_scanned ? null : (
				<Stack
					direction={"row"}
					gap={"10px"}
					sx={{
						zIndex: 20,
						position: "absolute",
						bottom: "20px",
						width: "calc(100% - 50px)",
						ml: "25px",
						height: "50px",
					}}
				>
					<Button
						fullWidth
						variant='contained'
						color='inherit'
						disableElevation
						onClick={() => (ShowList ? SetShowList(false) : openList())}
					>
						{ShowList ? "QR로 돌아가기" : "이름으로 추가"}
					</Button>
					<Button
						fullWidth
						variant='contained'
						disableElevation
						sx={{ color: "white" }}
						onClick={() => {
							router.push("/admin/dashboard");
						}}
					>
						돌아가기
					</Button>
				</Stack>
				)}
			</Box>
		</>
	);
};

export default withAdminAuth(AddUserPage);
