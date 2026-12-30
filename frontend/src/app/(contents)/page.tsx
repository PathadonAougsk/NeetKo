import HeroBanner from "@/components/landing/hero-banner";
import NewArrivalsSection from "@/components/landing/new-arrivals-section";
import PopularSection from "@/components/landing/popular-section";
import RecommendedSection from "@/components/landing/recommended-section";

export default function Home() {
  return (
    <>
      <HeroBanner></HeroBanner>
      <main>
        <PopularSection></PopularSection>
        <NewArrivalsSection></NewArrivalsSection>
        <RecommendedSection></RecommendedSection>
      </main>
    </>
  );
}
