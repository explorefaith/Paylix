# Provider marks

The provider artwork lives here, named after the provider key:

    bkash.png       nagad.png       rocket.png      upay.png
    mcash.png       ok-wallet.png   tap.png         cellfin.png
    pathao-pay.png  marcent.png

They are rendered at 18×18 in the payments ledger, the payment drawer and the
trusted sender list (the overview's per-provider breakdown is text only). The
source images are wider than they are tall — bKash and Nagad are 612×408, Rocket
is 350×350 — and each is drawn inside the square box with `object-fit: contain`,
so the mark keeps its own proportions. PNG with a transparent background.

`ProviderLogo` only requests a file whose name is on its own list, so a provider
the API reports but we have no mark for falls back to a coloured initial instead
of a broken image.

The artwork comes from the [Bd-MFS-Logo](https://github.com/mdmubarokhosin/Bd-MFS-Logo)
collection (PNG set). That repository also ships SVG versions of the same marks,
but they are 1.6–5.6 MB autotraces of the bitmaps, and Next's image optimiser
refuses SVG unless `dangerouslyAllowSVG` is turned on — so the PNGs are what is
installed here.

SwipPay only parses bKash, Nagad and Rocket today. The other marks are staged so
that adding a provider to the catalog and the parser registry is the only work
left.

Note that these are third-party trademarks: using the marks in your own product
is a permission question for the account holder, not something the code can
settle.
