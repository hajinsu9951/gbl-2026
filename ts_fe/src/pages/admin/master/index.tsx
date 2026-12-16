import React, { useEffect, useState } from "react";
import { Box, Button, Chip, InputBase, Stack, Tab, Tabs, Typography } from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import { useRouter } from "next/router";
import { useDispatch } from "react-redux";

import {
  getMasterInfo,
  updateMasterInfo,
  masterCheck,
  adminBooths,
  adminScores,
  adminResetScores,
  adminAddBoothCode,
  adminDeleteBoothCode,
  adminDeleteBooth,
  adminSendNotice,
} from "@/lib/master";
import { setSiteInfo } from "@/store/siteinfo-slice";

const inputSx = { bgcolor: "rgb(240,240,240)", borderRadius: 2, px: 2, py: 1.5, fontSize: 16 };
const mainBtnSx = {
  bgcolor: "#ffa600",
  color: "white",
  fontWeight: 700,
  borderRadius: 2,
  fontSize: 16,
  py: 1.5,
  "&:hover": { bgcolor: "#ffa600" },
};
const errText = (e: any) => e?.response?.data?.error || e?.message || "오류가 발생했습니다.";

// ---------- 사이트 설정 ----------
const SiteTab = ({ pw }: { pw: string }) => {
  const dispatch = useDispatch();
  const [siteTitle, setSiteTitle] = useState("");
  const [projectName, setProjectName] = useState("");
  const [year, setYear] = useState("");
  const [msg, setMsg] = useState("");

  useEffect(() => {
    getMasterInfo()
      .then((data) => {
        setSiteTitle(data.sitename || "");
        setProjectName(data.projectname || "");
        setYear(data.year ? String(data.year) : "");
      })
      .catch(() => setMsg("사이트 정보를 불러오지 못했습니다."));
  }, []);

  const apply = async () => {
    if (!siteTitle || !projectName || !year) {
      setMsg("모든 항목을 입력해 주세요.");
      return;
    }
    try {
      await updateMasterInfo({ sitename: siteTitle, projectname: projectName, year: Number(year) }, pw);
      dispatch(setSiteInfo({ siteTitle, projectName, year }));
      setMsg("저장했습니다. 모든 화면에 적용됩니다.");
    } catch (e) {
      setMsg("저장에 실패했습니다.");
    }
  };

  return (
    <Stack gap={1.5}>
      <Typography fontWeight={700}>사이트 제목</Typography>
      <InputBase placeholder='예) GBL2026' value={siteTitle} onChange={(e) => setSiteTitle(e.target.value)} sx={inputSx} />
      <Typography fontWeight={700}>프로젝트 이름</Typography>
      <InputBase placeholder='예) GBL' value={projectName} onChange={(e) => setProjectName(e.target.value)} sx={inputSx} />
      <Typography fontWeight={700}>연도</Typography>
      <InputBase placeholder='예) 2026' value={year} onChange={(e) => setYear(e.target.value)} sx={inputSx} />
      <Button variant='contained' disableElevation sx={mainBtnSx} onClick={apply}>
        적용하기
      </Button>
      {msg ? <Typography color='text.secondary'>{msg}</Typography> : null}
    </Stack>
  );
};

// ---------- 부스 현황 ----------
const BoothTab = ({ pw }: { pw: string }) => {
  const [list, setList] = useState<any[]>([]);
  const [code, setCode] = useState("");
  const [msg, setMsg] = useState("");

  const load = () =>
    adminBooths(pw)
      .then((r) => setList(r.data?.booths ?? []))
      .catch((e) => setMsg(errText(e)));

  useEffect(() => {
    load();
    const t = setInterval(load, 5000);
    return () => clearInterval(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const addCode = () => {
    if (!code.trim()) return;
    adminAddBoothCode(pw, code.trim())
      .then(() => {
        setMsg(`부스 코드 '${code.trim()}'를 만들었습니다. 운영자는 이 코드로 로그인합니다.`);
        setCode("");
        load();
      })
      .catch((e) => setMsg(errText(e)));
  };

  const created = list.filter((b) => b.created).length;

  return (
    <Stack gap={1.5}>
      <Typography color='text.secondary' fontSize={14}>
        부스 코드 {list.length}개 · 부스를 만든 곳 {created}개. 운영자는 /admin 에서 부스 코드로 로그인해 부스를 만듭니다.
      </Typography>
      <Stack direction='row' gap={1}>
        <InputBase placeholder='새 부스 코드' value={code} onChange={(e) => setCode(e.target.value)} sx={{ ...inputSx, flex: 1 }} />
        <Button variant='contained' disableElevation sx={{ ...mainBtnSx, px: 3 }} onClick={addCode}>
          추가
        </Button>
      </Stack>
      {msg ? <Typography color='text.secondary'>{msg}</Typography> : null}
      {list.map((b) => (
        <Box key={b.code} bgcolor='rgb(246,246,246)' borderRadius={2} p={1.5}>
          <Stack direction='row' justifyContent='space-between' alignItems='center' gap={1}>
            <Box minWidth={0}>
              <Typography fontWeight={800}>
                {b.code}{" "}
                {b.created ? (
                  <Chip size='small' label={b.complexity === 0 ? "체험 가능" : "체험중"} color={b.complexity === 0 ? "primary" : "warning"} />
                ) : (
                  <Chip size='small' label='아직 안 만듦' />
                )}
              </Typography>
              {b.created ? (
                <Typography fontSize={14} color='text.secondary' noWrap>
                  {b.name} · {b.part} · {b.time_slot} · 체험자 {b.participants}명 · 문제 {b.problems}개
                </Typography>
              ) : null}
            </Box>
            <Stack direction='row' gap={0.5} flexShrink={0}>
              {b.created ? (
                <Button
                  size='small'
                  color='warning'
                  onClick={() => {
                    if (!confirm(`'${b.name}' 부스 내용(문제·점수 포함)을 지울까요? 부스 코드는 남습니다.`)) return;
                    adminDeleteBooth(pw, b.bid).then(load).catch((e) => setMsg(errText(e)));
                  }}
                >
                  부스 지우기
                </Button>
              ) : null}
              <Button
                size='small'
                color='error'
                onClick={() => {
                  if (!confirm(`부스 코드 '${b.code}'와 그 부스를 모두 지울까요?`)) return;
                  adminDeleteBoothCode(pw, b.bid).then(load).catch((e) => setMsg(errText(e)));
                }}
              >
                코드 지우기
              </Button>
            </Stack>
          </Stack>
        </Box>
      ))}
    </Stack>
  );
};

// ---------- 점수 ----------
const ScoreTab = ({ pw }: { pw: string }) => {
  const [rows, setRows] = useState<any[]>([]);
  const [rules, setRules] = useState<any>({});
  const [msg, setMsg] = useState("");

  const load = () =>
    adminScores(pw)
      .then((r) => {
        setRows(r.data?.scores ?? []);
        setRules(r.data?.rules ?? {});
      })
      .catch((e) => setMsg(errText(e)));

  useEffect(() => {
    load();
    const t = setInterval(load, 5000);
    return () => clearInterval(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const downloadCsv = () => {
    const head = "등수,이름,총점,QR,소개,문제,참여부스수";
    const body = rows.map((r) => [r.rank, `"${(r.name || "").replace(/"/g, '""')}"`, r.total, r.qr, r.view, r.problem, r.booths].join(","));
    const blob = new Blob(["﻿" + [head, ...body].join("\n")], { type: "text/csv;charset=utf-8" });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = "GBL_점수.csv";
    a.click();
  };

  const reset = () => {
    if (!confirm("모든 점수와 부스 체험자 기록을 지웁니다. 되돌릴 수 없습니다. 계속할까요?")) return;
    if (prompt("확인을 위해 '초기화'라고 입력하세요.") !== "초기화") return;
    adminResetScores(pw)
      .then(() => {
        setMsg("점수를 초기화했습니다.");
        load();
      })
      .catch((e) => setMsg(errText(e)));
  };

  return (
    <Stack gap={1.5}>
      <Box bgcolor='rgb(255,246,225)' borderRadius={2} p={1.5}>
        <Typography fontWeight={800} mb={0.5}>
          점수 규칙 (부스마다 한 번씩)
        </Typography>
        <Typography fontSize={14}>
          · 운영자 QR 확인 {rules.qr ?? 100}점 · 부스 소개 화면 20초 보기 {rules.view ?? 10}점 · 문제 맞히기: 문제별 배점(운영자가 정함, 한 번만 제출)
          <br />· 동점은 같은 등수
        </Typography>
      </Box>
      <Stack direction='row' gap={1}>
        <Button variant='outlined' onClick={downloadCsv} disabled={rows.length === 0}>
          엑셀용 CSV 받기
        </Button>
        <Button variant='outlined' color='error' onClick={reset}>
          점수 초기화
        </Button>
      </Stack>
      {msg ? <Typography color='text.secondary'>{msg}</Typography> : null}
      <Typography color='text.secondary' fontSize={14}>
        참여자 {rows.length}명
      </Typography>
      <Box component='table' sx={{ width: "100%", borderCollapse: "collapse", fontSize: 14, "& td, & th": { borderBottom: "1px solid #eee", p: "6px 4px", textAlign: "right" }, "& td:nth-of-type(2), & th:nth-of-type(2)": { textAlign: "left" } }}>
        <thead>
          <tr>
            <th>등수</th>
            <th>이름</th>
            <th>총점</th>
            <th>QR</th>
            <th>소개</th>
            <th>문제</th>
            <th>부스</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.uid}>
              <td>{r.rank}</td>
              <td>{r.name || "(이름 없음)"}</td>
              <td>
                <b>{r.total}</b>
              </td>
              <td>{r.qr}</td>
              <td>{r.view}</td>
              <td>{r.problem}</td>
              <td>{r.booths}</td>
            </tr>
          ))}
        </tbody>
      </Box>
    </Stack>
  );
};

// ---------- 공지 ----------
const NoticeTab = ({ pw }: { pw: string }) => {
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [msg, setMsg] = useState("");
  const send = () => {
    if (!title.trim() || !content.trim()) {
      setMsg("제목과 내용을 입력해 주세요.");
      return;
    }
    adminSendNotice(pw, title.trim(), content.trim())
      .then(() => {
        setMsg("공지를 올렸습니다. 참여자 '공지' 화면에 바로 보입니다.");
        setTitle("");
        setContent("");
      })
      .catch((e) => setMsg(errText(e)));
  };
  return (
    <Stack gap={1.5}>
      <InputBase placeholder='제목 (예: 10분 남았습니다)' value={title} onChange={(e) => setTitle(e.target.value)} sx={inputSx} />
      <InputBase placeholder='내용' multiline minRows={3} value={content} onChange={(e) => setContent(e.target.value)} sx={inputSx} />
      <Button variant='contained' disableElevation sx={mainBtnSx} onClick={send}>
        공지 올리기
      </Button>
      {msg ? <Typography color='text.secondary'>{msg}</Typography> : null}
    </Stack>
  );
};

const MasterPage = () => {
  const [pw, setPw] = useState("");
  const [authed, setAuthed] = useState(false);
  const [error, setError] = useState("");
  const [tab, setTab] = useState(0);
  const router = useRouter();

  // 새로 고침해도 다시 로그인하지 않게(탭을 닫으면 지워짐)
  useEffect(() => {
    const saved = sessionStorage.getItem("masterpw");
    if (saved) {
      masterCheck(saved)
        .then(() => {
          setPw(saved);
          setAuthed(true);
        })
        .catch(() => sessionStorage.removeItem("masterpw"));
    }
  }, []);

  const handleLogin = async () => {
    setError("");
    try {
      await masterCheck(pw);
      sessionStorage.setItem("masterpw", pw);
      setAuthed(true);
    } catch (e: any) {
      setError(e?.response?.status === 401 ? "비밀번호가 올바르지 않습니다." : errText(e));
    }
  };

  if (!authed) {
    return (
      <Box minHeight='100vh' display='flex' flexDirection='column' justifyContent='center' alignItems='center' gap={2}>
        <Button startIcon={<ArrowBackIcon />} variant='text' onClick={() => router.back()} sx={{ position: "absolute", top: 40, left: 40 }}>
          뒤로가기
        </Button>
        <Typography variant='h5' fontWeight={800}>
          전체 관리자
        </Typography>
        <Box width={300}>
          <InputBase
            id='master-password'
            name='master-password'
            fullWidth
            type='password'
            placeholder='비밀번호를 입력하세요.'
            value={pw}
            onChange={(e) => setPw(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") handleLogin();
            }}
            sx={{ ...inputSx, mb: 2 }}
          />
          <Button fullWidth variant='contained' disableElevation sx={mainBtnSx} onClick={handleLogin}>
            로그인
          </Button>
          {error && (
            <Typography color='error' mt={1} fontSize={14}>
              {error}
            </Typography>
          )}
        </Box>
      </Box>
    );
  }

  return (
    <Box p={3} maxWidth={720} mx='auto' height='100vh' overflow='auto' boxSizing='border-box'>
      <Stack direction='row' justifyContent='space-between' alignItems='center'>
        <Button startIcon={<ArrowBackIcon />} variant='text' onClick={() => router.push("/booth")}>
          부스 목록으로
        </Button>
        <Button
          color='inherit'
          onClick={() => {
            sessionStorage.removeItem("masterpw");
            setAuthed(false);
            setPw("");
          }}
        >
          로그아웃
        </Button>
      </Stack>
      <Typography variant='h4' fontWeight={800} mt={1}>
        전체 관리자
      </Typography>
      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ my: 2 }} variant='scrollable'>
        <Tab label='점수' />
        <Tab label='부스' />
        <Tab label='공지' />
        <Tab label='사이트 설정' />
      </Tabs>
      {tab === 0 ? <ScoreTab pw={pw} /> : null}
      {tab === 1 ? <BoothTab pw={pw} /> : null}
      {tab === 2 ? <NoticeTab pw={pw} /> : null}
      {tab === 3 ? <SiteTab pw={pw} /> : null}
      <Box height={60} />
    </Box>
  );
};

export default MasterPage;
