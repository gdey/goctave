% scalar struct with fields of many kinds
s.num = 1;
s.frac = 2.5;
s.neg = -3;
s.str = 'hello';
s.empty_str = '';
s.vec = [1 2 3];
s.col = [1; 2];
s.mat = [1 2; 3 4];
s.bool = true;
s.int = int8(7);
s.cplx = 1 + 2i;
s.none = [];
s.rng = 1:4;
s.sgl = single(1.5);
s
printf("done\n");
