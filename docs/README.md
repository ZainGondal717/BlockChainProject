# ZakatChain Documentation

This folder contains comprehensive documentation for the ZakatChain project.

## Contents

### 1. Research Article
- **RESEARCH_ARTICLE.md** - Full IEEE-format research paper content
  - Title: "ZakatChain: A Decentralized Cryptocurrency Wallet with Automated Zakat Deduction Using UTXO-Based Custom Blockchain"
  - 7,500+ words covering system design, implementation, and evaluation
  - Ready for conversion to IEEE template DOCX format

### 2. API Documentation
See main README.md for complete API reference with all endpoints, request/response examples, and authentication details.

### 3. Architecture Documentation
See main README.md for:
- System architecture diagrams (Mermaid format)
- Request flow diagrams
- Blockchain data flow
- Database ERD

### 4. Deployment Guide
See main README.md for:
- Local installation instructions
- Docker deployment
- Frontend deployment (Vercel/Netlify)
- Database setup (Supabase)

## Creating IEEE DOCX Document

To create the final IEEE-formatted research article:

### Step 1: Download IEEE Template

1. Visit: https://www.ieee.org/conferences/publishing/templates.html
2. Download "Microsoft Word Template (US Letter)"
3. Extract the ZIP file

### Step 2: Open Template

1. Open `bare_conf.docx` or `bare_jrnl.docx` (depending on conference vs journal)
2. This provides the proper IEEE formatting

### Step 3: Copy Content

1. Open `RESEARCH_ARTICLE.md` from this folder
2. Copy sections sequentially into the Word template
3. Apply IEEE heading styles:
   - Section I (Title case, bold, centered for main sections)
   - A. Subsection (Italic, left-aligned)
   - 1) Sub-subsection (Italic, numbered)

### Step 4: Format References

Current references use placeholder format. Update to IEEE style:

**IEEE Format:**
```
[1] S. Nakamoto, "Bitcoin: A peer-to-peer electronic cash system," 2008. [Online]. Available: https://bitcoin.org/bitcoin.pdf
```

**Tools:**
- IEEE Reference Helper: https://ieeeauthorcenter.ieee.org/
- Zotero with IEEE style
- Mendeley with IEEE CSL

### Step 5: Add Figures

Convert Mermaid diagrams from README.md to images:

1. Go to https://mermaid.live/
2. Paste Mermaid code
3. Export as PNG (300 DPI minimum)
4. Insert in Word document
5. Add captions:
   ```
   Fig. 1. System Architecture Diagram
   Fig. 2. Request Flow Sequence
   Fig. 3. Database ERD
   ```

### Step 6: Format Tables

Tables should be:
- Centered
- 8pt or 9pt font
- Caption above table: "TABLE I. PERFORMANCE METRICS"
- Use IEEE table styles

### Step 7: Add Author Information

At the end of the document:

```
[AUTHOR PHOTO]

FirstName LastName received the B.S. degree in Computer Science from University Name in Year, and the M.S. degree from University Name in Year. He is currently pursuing the Ph.D. degree at University Name.

His research interests include blockchain technology, Islamic fintech, and distributed systems.

Mr. LastName is a member of IEEE Computer Society.
```

### Step 8: Final Checks

- [ ] Two-column layout throughout
- [ ] All figures referenced in text as "Fig. 1", "Fig. 2", etc.
- [ ] All tables referenced as "TABLE I", "TABLE II", etc.
- [ ] References numbered sequentially [1], [2], [3]...
- [ ] Abstract in italics within box
- [ ] Keywords listed after abstract
- [ ] Author names and affiliations formatted per IEEE guidelines
- [ ] Equations numbered (1), (2), (3)... on right margin
- [ ] No page numbers (IEEE adds during publication)
- [ ] File saved as DOCX (not DOC or PDF)

### Step 9: Generate PDF

1. In Word, go to File → Save As
2. Choose "PDF" format
3. Ensure "Standard (publishing online and printing)" quality
4. This creates the submission-ready PDF

### Step 10: Validate

Use IEEE PDF eXpress (if available):
1. Create account at https://ieee-pdf-express.org/
2. Upload your PDF
3. System checks IEEE compliance
4. Download validated PDF

## Alternative: LaTeX Template

If you prefer LaTeX:

1. Download IEEE LaTeX template: https://www.ieee.org/conferences/publishing/templates.html
2. Use `IEEEtran.cls` document class
3. Convert RESEARCH_ARTICLE.md content to LaTeX format
4. Compile with pdflatex or XeLaTeX

**Advantages of LaTeX:**
- Better equation formatting
- Automatic reference management (BibTeX)
- Consistent formatting
- Version control friendly

## Plagiarism Check

Before submission, check originality:

1. **IEEE CrossCheck**: Automatic during submission (uses Turnitin)
2. **Acceptable Similarity**: < 15% overall, < 5% per source
3. **Exclude**: Quotes, references, common phrases, methodology sections

**Tips to reduce similarity:**
- Paraphrase extensively
- Use original examples and data
- Cite all sources properly
- Don't copy large blocks from other papers

## Peer Review Preparation

After submission, prepare for reviewer comments:

**Common Reviewer Concerns:**
1. **Novelty**: What's new compared to existing work?
   - Answer: First UTXO blockchain with automated Islamic finance
   
2. **Performance**: Is it scalable?
   - Answer: 1-4 TPS sufficient for use case, future work addresses scaling
   
3. **Evaluation**: Is testing comprehensive?
   - Answer: 1000-block tests, 10k transaction tests, security analysis
   
4. **Comparison**: How does it compare to alternatives?
   - Answer: Table comparing with Bitcoin, Ethereum, existing Islamic fintech
   
5. **Limitations**: What are the weaknesses?
   - Answer: Centralized scheduler, fixed difficulty (acknowledged in Discussion)

## Citation Information

**Cite this work as:**

```
[Your Name], "ZakatChain: A Decentralized Cryptocurrency Wallet with Automated Zakat Deduction Using UTXO-Based Custom Blockchain," in Proc. [Conference Name], [Location], [Year], pp. [pages].
```

**BibTeX:**
```bibtex
@inproceedings{yourname2024zakatchain,
  title={ZakatChain: A Decentralized Cryptocurrency Wallet with Automated Zakat Deduction Using UTXO-Based Custom Blockchain},
  author={[Your Name] and [Co-authors]},
  booktitle={Proceedings of [Conference Name]},
  year={2024},
  organization={IEEE}
}
```

## Presentation Materials

For conference presentation, create:

1. **Slides**: 15-20 slides covering:
   - Problem statement (2 slides)
   - Related work (1 slide)
   - System design (4 slides)
   - Implementation (3 slides)
   - Results (4 slides)
   - Conclusion (1 slide)
   - Q&A (1 slide)

2. **Demo Video**: 2-3 minutes showing:
   - User registration
   - Sending transaction
   - Viewing Zakat history
   - Block explorer navigation

3. **Poster**: For poster sessions (if applicable)

## Contact for Questions

For documentation questions:
- GitHub Issues: https://github.com/yourusername/zakatchain/issues
- Email: [your email]

## License

Documentation licensed under Creative Commons Attribution 4.0 International (CC BY 4.0)

---

**Last Updated:** January 2024  
**Document Version:** 1.0
