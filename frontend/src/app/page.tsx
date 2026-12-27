import Banner from "@/components/banner";
import Interest from "@/components/interest";
import NavBar from "@/components/navbar";
import News from "@/components/new";
import Recently from "@/components/recently";

export default function Home() {
  return (
    <>
      <NavBar></NavBar>
      <Banner></Banner>
      <Recently></Recently>
      <News></News>
      <Interest></Interest>
    </>
  );
}
